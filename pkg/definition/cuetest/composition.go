/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cuetest

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
)

// Composition step commands.
const (
	stepApply  = "apply"
	stepPlan   = "plan"
	stepDelete = "delete"
)

// compositionCluster is where a #CompositionRun runs its component.
const compositionCluster = "local"

// compositionProviders are a composition's providers as its tests see them:
// every call that reaches outside is mocked.
var compositionProviders = &providerSet{
	packages: velacuex.CompositionPackages,
	unmockable: map[string]string{
		"vela/composition": "is the engine the case runs",
		"vela/base64":      "has no side effects",
		"vela/cue":         "has no side effects",
	},
	unmatched: func(path, def, _ string, params []byte) error {
		return fmt.Errorf("unmocked call %s.%s with $params %s: a composition test mocks every call that reaches outside", path, def, params)
	},
}

// CompositionInput is what a #CompositionRun case runs.
type CompositionInput struct {
	// Packages are the CueX Packages the definitions import.
	Packages []cuexruntime.Package
	// Definitions are the definitions the engine reads, the case's own
	// included, by name.
	Definitions map[string]*composition.Definition
	Drift       composition.DriftPolicy
	Steps       []CompositionStep
}

// CompositionStep is one reconcile, plan or delete of a #CompositionRun.
type CompositionStep struct {
	Command string
	// Parameter replaces the properties from this step on; nil keeps them.
	Parameter map[string]any
	After     time.Duration
	Mocks     Mocks
	Expect    cue.Value
}

// compositionInput loads a #CompositionRun case's packages, definitions,
// drift policy and steps.
func (l *loader) compositionInput(file string, v cue.Value, subject Subject, caseMocks Mocks) (*CompositionInput, error) {
	def, err := compositionDefinition(subject)
	if err != nil {
		return nil, err
	}
	in := &CompositionInput{Definitions: map[string]*composition.Definition{def.Name: def}}
	var packages, definitions []string
	if err := decodeIfSet(v, "packages", &packages); err != nil {
		return nil, err
	}
	if err := decodeIfSet(v, "definitions", &definitions); err != nil {
		return nil, err
	}
	for _, p := range packages {
		pkg, err := loadPackageFile(filepath.Join(filepath.Dir(file), p))
		if err != nil {
			return nil, fmt.Errorf("packages: %s: %w", p, err)
		}
		in.Packages = append(in.Packages, pkg)
	}
	for _, ref := range definitions {
		s, err := l.subject(file, ref, KindComponent)
		if err != nil {
			return nil, fmt.Errorf("definitions: %w", err)
		}
		d, err := compositionDefinition(s)
		if err != nil {
			return nil, fmt.Errorf("definitions: %w", err)
		}
		in.Definitions[d.Name] = d
	}
	if in.Drift, err = compositionDrift(v.LookupPath(cue.ParsePath("drift"))); err != nil {
		return nil, fmt.Errorf("drift: %w", err)
	}
	steps, err := v.LookupPath(cue.ParsePath("steps")).List()
	if err != nil {
		return nil, fmt.Errorf("steps: %w", err)
	}
	for i := 0; steps.Next(); i++ {
		s := steps.Value()
		step := CompositionStep{Expect: s.LookupPath(cue.ParsePath("expect"))}
		if err := s.LookupPath(cue.ParsePath("command")).Decode(&step.Command); err != nil {
			return nil, fmt.Errorf("steps[%d].command: %w", i, err)
		}
		if p := s.LookupPath(cue.ParsePath("parameter")); p.Exists() {
			if err := p.Validate(cue.Concrete(true)); err != nil {
				return nil, fmt.Errorf("steps[%d].parameter must be concrete: %w", i, err)
			}
			if err := p.Decode(&step.Parameter); err != nil {
				return nil, fmt.Errorf("steps[%d].parameter: %w", i, err)
			}
		}
		var after string
		if err := decodeIfSet(s, "after", &after); err != nil {
			return nil, fmt.Errorf("steps[%d]: %w", i, err)
		}
		if after != "" {
			if step.After, err = time.ParseDuration(after); err != nil {
				return nil, fmt.Errorf("steps[%d].after: %w", i, err)
			}
		}
		if step.Mocks, err = parseMocksFor(s.LookupPath(cue.ParsePath("mocks")), compositionProviders); err != nil {
			return nil, fmt.Errorf("steps[%d].%w", i, err)
		}
		step.Mocks = step.Mocks.then(caseMocks)
		if err := checkErrorCategories(step.Expect.LookupPath(cue.ParsePath("error"))); err != nil {
			return nil, fmt.Errorf("steps[%d]: %w", i, err)
		}
		if err := checkReferencedAttributes(step.Expect); err != nil {
			return nil, fmt.Errorf("steps[%d]: %w", i, err)
		}
		in.Steps = append(in.Steps, step)
	}
	return in, nil
}

// then is m with others' mocks after its own, so a step's answer first and
// the case's answer what it leaves.
func (m Mocks) then(others Mocks) Mocks {
	out := Mocks{}
	for _, src := range []Mocks{m, others} {
		for path, defs := range src {
			if out[path] == nil {
				out[path] = map[string][]Mock{}
			}
			for def, mocks := range defs {
				out[path][def] = append(out[path][def], mocks...)
			}
		}
	}
	return out
}

func decodeIfSet(v cue.Value, field string, into any) error {
	f := v.LookupPath(cue.ParsePath(field))
	if !f.Exists() {
		return nil
	}
	if err := f.Decode(into); err != nil {
		return fmt.Errorf("%s: %w", field, err)
	}
	return nil
}

// compositionDefinition is s as the engine reads it.
func compositionDefinition(s Subject) (*composition.Definition, error) {
	return &composition.Definition{Name: s.Name, Namespace: "vela-system", Revision: "test", Template: s.Template,
		HealthPolicy: s.HealthPolicy, CustomStatus: s.CustomStatus, Composition: isComposition(s)}, nil
}

// loadPackageFile reads a CueX Package, as YAML or JSON.
func loadPackageFile(file string) (cuexruntime.Package, error) {
	//nolint:gosec // the package file is the one the test file names
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	pkg := &v1alpha1.Package{}
	if err := yaml.Unmarshal(raw, pkg); err != nil {
		return nil, err
	}
	if pkg.Spec.Path == "" {
		return nil, fmt.Errorf("not a Package: spec.path is empty")
	}
	return cuexruntime.NewExternalPackage(pkg)
}

func compositionDrift(v cue.Value) (composition.DriftPolicy, error) {
	if !v.Exists() {
		return composition.DriftPolicy{}, nil
	}
	var spec struct {
		Mode           string   `json:"mode"`
		Deletion       string   `json:"deletion"`
		Ignore         []string `json:"ignore"`
		MaxCorrections int      `json:"maxCorrections"`
		Window         string   `json:"window"`
		Adopt          []struct {
			Path string         `json:"path"`
			Kind string         `json:"kind"`
			ID   map[string]any `json:"id"`
		} `json:"adopt"`
	}
	if err := v.Decode(&spec); err != nil {
		return composition.DriftPolicy{}, err
	}
	limit, window, err := composition.DriftLimits(spec.MaxCorrections, spec.Window)
	if err != nil {
		return composition.DriftPolicy{}, err
	}
	got := composition.DriftPolicy{Mode: spec.Mode, MaxCorrections: limit, Window: window,
		Orphan: spec.Deletion == "orphan", Ignore: spec.Ignore}
	for _, a := range spec.Adopt {
		got.Adopt = append(got.Adopt, composition.Adopt{Path: a.Path, Kind: a.Kind, ID: a.ID})
	}
	return got, nil
}

// runComposition runs a #CompositionRun case's steps in order, each against
// what the steps before it left, and returns every step's failures.
func (c *Case) runComposition() []string {
	in := c.Composition
	run := &compositionRun{
		store:   composition.NewMemoryStore(),
		secrets: &testSecrets{data: map[string]map[string]string{}},
		plain:   &testPlain{parts: map[string]composition.PlainComponent{}},
		now:     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		name:    or(c.Input.Context.Name, "test"),
		typ:     c.Subject.Name,
		props:   c.Input.Parameter,
		app: composition.App{Name: or(c.Input.Context.AppName, "test-app"),
			Namespace: or(c.Input.Context.AppNamespace, or(c.Input.Context.Namespace, "default"))},
	}
	var failures []string
	for i, step := range in.Steps {
		result, err := run.step(in, step)
		for _, f := range c.checkAgainst(step.Expect, result, err) {
			failures = append(failures, fmt.Sprintf("steps[%d] (%s): %s", i, step.Command, f))
		}
	}
	return failures
}

// compositionRun is what a #CompositionRun's steps share: the engine's
// state, the Secrets written and the plain parts applied, and the clock.
type compositionRun struct {
	store     *composition.MemoryStore
	secrets   *testSecrets
	plain     *testPlain
	now       time.Time
	name, typ string
	props     map[string]any
	app       composition.App
}

// drift is the case's policy, an adopt with no path naming the component
// and a path under it given as from the component.
func (r *compositionRun) drift(d composition.DriftPolicy) composition.DriftPolicy {
	adopt := make([]composition.Adopt, 0, len(d.Adopt))
	for _, a := range d.Adopt {
		a.Path = strings.TrimSuffix(r.name+"/"+a.Path, "/")
		adopt = append(adopt, a)
	}
	d.Adopt = adopt
	return d
}

func (r *compositionRun) step(in *CompositionInput, step CompositionStep) (map[string]any, error) {
	if step.Parameter != nil {
		r.props = step.Parameter
	}
	r.now = r.now.Add(step.After)
	rec := &recorder{}
	pkgs, err := compositionProviders.wrap(step.Mocks, rec)
	if err != nil {
		return nil, caseFailure(err.Error())
	}
	now := r.now
	engine := &composition.Engine{
		Compiler:     cuex.NewCompilerWithInternalPackages(append(pkgs, in.Packages...)...),
		Definitions:  testDefinitions(in.Definitions),
		Plain:        r.plain,
		Store:        r.store,
		App:          r.app,
		Now:          func() time.Time { return now },
		ReadInterval: composition.DefaultReadInterval,
		Drift:        r.drift(in.Drift),
		Secrets:      r.secrets,
	}
	ctx := context.Background()
	placement := composition.Placement{Cluster: compositionCluster, Namespace: r.app.Namespace}
	result := map[string]any{}
	switch step.Command {
	case stepPlan:
		plan, err := engine.Plan(ctx, r.name, r.typ, r.props, placement)
		if err != nil {
			return result, err
		}
		result["plan"] = planResult(plan)
	case stepDelete:
		res, err := engine.Delete(ctx, r.name, compositionCluster)
		if err != nil {
			return result, err
		}
		held, orphaned := map[string]any{}, map[string]any{}
		for _, h := range res.Held {
			held[h.Path] = toAny(h.Errs)
		}
		for _, o := range res.Orphaned {
			orphaned[o.Path] = o.Message()
		}
		result["held"], result["orphaned"] = held, orphaned
		result["deleted"] = len(res.Held) == 0 && r.store.Get(r.name, compositionCluster) == nil
	default:
		res, err := engine.Reconcile(ctx, r.name, r.typ, r.props, placement)
		if err != nil {
			return result, err
		}
		result["settled"], result["healthy"], result["failed"] = res.Settled, res.Healthy, res.Failed
		result["message"] = res.Message
		// Outputs are there once settled; before then the step has none.
		result["outputs"] = map[string]any{}
		if res.Outputs != nil {
			result["outputs"] = toAny(res.Outputs)
		}
		result["errors"] = toAny(append([]string{}, res.Errs...))
	}
	parts := map[string]any{}
	for _, e := range r.store.List() {
		parts[e.Path] = r.part(e)
	}
	if own, ok := parts[r.name].(map[string]any); ok {
		result["records"], result["drift"] = own["records"], own["drift"]
	} else {
		result["records"], result["drift"] = []any{}, []any{}
	}
	result["parts"] = parts
	result["secrets"] = r.secrets.snapshot()
	result["calls"] = callsResult(rec.calls)
	if len(rec.refused) > 0 {
		// A run the engine carried on past an unmocked call tells the case
		// nothing, whatever it expects.
		return result, caseFailure(rec.refused[0])
	}
	return result, nil
}

// part is an entry as a step's expect reads it.
func (r *compositionRun) part(e v1beta1.CompositionEntry) map[string]any {
	records := []any{}
	for _, rec := range e.Records {
		records = append(records, map[string]any{"kind": rec.Kind, "id": rawMap(rec.ID), "fields": rawMap(rec.Fields)})
	}
	observed := rawMap(e.Observed)
	drift, _ := observed["drift"].([]any)
	if drift == nil {
		drift = []any{}
	}
	p := map[string]any{"type": e.Type, "settled": e.Settled, "healthy": e.Healthy, "failed": e.Failed,
		"message": e.Message, "records": records, "drift": drift, "outputs": rawMap(e.Outputs)}
	if c, ok := r.plain.get(e.Path); ok {
		p["properties"] = toAny(c.Properties)
	}
	return p
}

func planResult(p *composition.PlanResult) map[string]any {
	changes := []any{}
	for _, c := range p.Changes {
		calls := []any{}
		for _, call := range c.Calls {
			calls = append(calls, map[string]any{"method": call.Method, "url": call.URL})
		}
		changes = append(changes, map[string]any{"path": c.Path, "type": c.Type, "action": c.Action,
			"fields": toAny(append([]string{}, c.Fields...)), "calls": calls})
	}
	return map[string]any{"changes": changes, "waiting": toAny(append([]string{}, p.Waiting...)), "hash": p.Hash()}
}

func rawMap(r *runtime.RawExtension) map[string]any {
	out := map[string]any{}
	if r != nil && len(r.Raw) > 0 {
		_ = json.Unmarshal(r.Raw, &out)
	}
	return out
}

// toAny is v as JSON decodes it, the shape expectations are matched against.
func toAny(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

// testDefinitions serves a case's definitions by name.
type testDefinitions map[string]*composition.Definition

func (d testDefinitions) Get(_ context.Context, typ string) (*composition.Definition, error) {
	if def, ok := d[typ]; ok {
		return def, nil
	}
	names := make([]string, 0, len(d))
	for n := range d {
		names = append(names, n)
	}
	sort.Strings(names)
	return nil, fmt.Errorf("no definition %q: the case has %s; name the file in definitions", typ, strings.Join(names, ", "))
}

// testSecrets keeps the Secrets a case's steps write.
type testSecrets struct {
	mu   sync.Mutex
	data map[string]map[string]string
}

func (s *testSecrets) Write(_ context.Context, _ composition.Placement, _ composition.SecretOwner, name string, data map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[name] = data
	return nil
}

func (s *testSecrets) Delete(_ context.Context, _ composition.Placement, _ composition.SecretOwner, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, name)
	return nil
}

func (s *testSecrets) snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]any{}
	for name, data := range s.data {
		out[name] = toAny(data)
	}
	return out
}

// testPlain applies plain parts by keeping them: each reads as healthy.
type testPlain struct {
	mu    sync.Mutex
	parts map[string]composition.PlainComponent
}

func (p *testPlain) get(path string) (composition.PlainComponent, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, ok := p.parts[path]
	return c, ok
}

func (p *testPlain) Apply(_ context.Context, c composition.PlainComponent) (*composition.PlainResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.parts[c.Path] = c
	return &composition.PlainResult{Healthy: true}, nil
}

func (p *testPlain) Check(context.Context, composition.PlainComponent, []common.ClusterObjectReference) (*composition.PlainResult, error) {
	return &composition.PlainResult{Healthy: true}, nil
}

func (p *testPlain) Delete(context.Context, []common.ClusterObjectReference) error { return nil }

// heldBack is whether a call is one the run's call mode keeps from being
// sent: a changing vela/http call while planning or observing. The real
// provider records or refuses it, so no mock answers it.
func heldBack(ctx context.Context, path string, params any) bool {
	if path != "vela/http" {
		return false
	}
	mode := callmode.From(ctx)
	if mode.Plan == nil && mode.ReadOnly == "" {
		return false
	}
	p, _ := params.(map[string]any)
	method, _ := p["method"].(string)
	return callmode.Changes(method)
}

// isComposition is whether s is a composition definition.
func isComposition(s Subject) bool {
	if s.Object == nil {
		return false
	}
	typ, _, _ := unstructured.NestedString(s.Object.Object, "spec", "type")
	return typ == string(v1beta1.ComponentTypeComposition)
}
