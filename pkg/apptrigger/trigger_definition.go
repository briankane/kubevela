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

package apptrigger

import (
	"context"
	_ "embed" // for the package's CUE
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"cuelang.org/go/cue"
	cueerrors "cuelang.org/go/cue/errors"
	"github.com/kubevela/kube-trigger/pkg/definition"
	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/cue/cuex/providers/base64"
	cueext "github.com/kubevela/pkg/cue/cuex/providers/cue"
	"github.com/kubevela/pkg/cue/cuex/providers/kube"
	"github.com/kubevela/pkg/cue/cuex/providers/semver"
	cuexutil "github.com/kubevela/pkg/cue/cuex/providers/util"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	velaruntime "github.com/kubevela/pkg/util/runtime"
	"github.com/kubevela/pkg/util/singleton"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/auth"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/clusterhealth"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/prometheus"
	cuexregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/features"
)

// MinPollInterval is the shortest interval a poll source may ask for.
const MinPollInterval = time.Minute

// Sources builds the sources TriggerDefinitions declare: every source type
// but resource-watcher, cronjob and application.
type Sources interface {
	// Source is what a trigger of type typ with props watches, polls or
	// schedules, and the Shaper its events go through, if any.
	Source(ctx context.Context, app *v1beta1.Application, typ string, props *runtime.RawExtension) (engine.Source, engine.Shaper, error)
	// Schema lists the fields typ's output has, for checking reads of
	// triggers.<name>.<field>; declared is false when the definition gives no
	// schema, and any field may be read.
	Schema(ctx context.Context, typ string) (fields []string, declared bool, err error)
}

// TriggerPackages are the packages a TriggerDefinition's template can import:
// reads only. Its kube reads and registry listings are held to the
// Application's namespace, and its Config reads to what that namespace may
// read. Adding one widens what every trigger source can do.
func TriggerPackages() []cuexruntime.Package {
	return []cuexruntime.Package{
		triggerKubePackage,
		cuexregistry.Package,
		velaconfig.Package,
		guardedhttp.SourcePackage,
		semver.Package,
		prometheus.Package,
		clusterhealth.Package,
		base64.Package,
		cueext.Package,
		cuexutil.Package,
	}
}

// TriggerCompiler runs TriggerDefinitions: TriggerPackages, and the Packages
// in vela-system as the workflow compiler loads them.
var TriggerCompiler = singleton.NewSingleton[*cuex.Compiler](func() *cuex.Compiler {
	return newTriggerCompiler(nil)
})

func newTriggerCompiler(dyn dynamic.Interface) *cuex.Compiler {
	compiler := cuex.NewCompilerWithInternalPackages(TriggerPackages()...)
	velacuex.LoadExternalPackages(compiler, "trigger source compiler", dyn)
	return compiler
}

//go:embed trigger_kube.cue
var triggerKubeTemplate string

var triggerKubePackage = velaruntime.Must(cuexruntime.NewInternalPackage(kube.ProviderName, triggerKubeTemplate,
	map[string]cuexruntime.ProviderFn{
		"get":  cuexruntime.GenericProviderFn[kube.ResourceParams, kube.ResourceReturns](actionGet),
		"list": cuexruntime.GenericProviderFn[kube.ListParams, kube.ListReturns](actionList),
	}))

// DefinitionSources reads TriggerDefinitions from vela-system and runs their
// templates as the controller, held to the Application's namespace.
type DefinitionSources struct {
	// Client must not be a cached one: a cache would watch every object the
	// templates read.
	Client client.Client
}

var _ Sources = DefinitionSources{}

// declaration is what a template says to watch, poll or schedule.
type declaration struct {
	Watch    *json.RawMessage `json:"watch,omitempty"`
	Poll     *pollDeclaration `json:"poll,omitempty"`
	Schedule *json.RawMessage `json:"schedule,omitempty"`
}

type pollDeclaration struct {
	// Interval between polls, as a duration such as 5m.
	Interval string `json:"interval,omitempty"`
}

// LoadTrigger reads the template of the trigger called name: a Definition of
// it first, then its TriggerDefinition.
func LoadTrigger(ctx context.Context, cli client.Reader, name string) (string, error) {
	if program, ok, err := v2Template(ctx, cli, name, "trigger"); ok || err != nil {
		return program, err
	}
	template, err := definition.LoadTrigger(ctx, cli, name)
	if meta.IsNoMatchError(err) {
		return "", fmt.Errorf("the TriggerDefinition CRD is not installed")
	}
	return template, err
}

// Source compiles typ's template with props and no provider calls, so it
// can run in admission, and reads what it declares.
func (d DefinitionSources) Source(ctx context.Context, app *v1beta1.Application, typ string, props *runtime.RawExtension) (engine.Source, engine.Shaper, error) {
	template, err := LoadTrigger(ctx, d.Client, typ)
	if err != nil {
		return engine.Source{}, nil, err
	}
	params, err := decodeProperties(props)
	if err != nil {
		return engine.Source{}, nil, fmt.Errorf("properties: %w", err)
	}
	if params == nil {
		params = map[string]interface{}{}
	}
	// The declaration may name the Application itself, as context.appName.
	self, err := json.Marshal(map[string]string{"appName": app.Name, "namespace": app.Namespace})
	if err != nil {
		return engine.Source{}, nil, err
	}
	v, err := TriggerCompiler.Get().CompileStringWithOptions(ctx, template+"\ncontext: "+string(self[:len(self)-1])+", ...}\n",
		cuex.WithExtraData("parameter", params), cuex.DisableResolveProviderFunctions{})
	if err != nil {
		return engine.Source{}, nil, err
	}
	if err := v.Validate(); err != nil {
		return engine.Source{}, nil, err
	}
	if p := v.LookupPath(cue.ParsePath("parameter")); p.Exists() {
		if err := p.Validate(cue.Final(), cue.Concrete(true)); err != nil {
			return engine.Source{}, nil, propertiesError(err)
		}
	}
	var decl declaration
	for _, f := range []string{"watch", "poll", "schedule"} {
		fv := v.LookupPath(cue.ParsePath(f))
		if !fv.Exists() {
			continue
		}
		raw, err := fv.MarshalJSON()
		if err != nil {
			return engine.Source{}, nil, fmt.Errorf("TriggerDefinition %s: %s must be concrete once its properties are given: %w", typ, f, err)
		}
		switch f {
		case "watch":
			m := json.RawMessage(raw)
			decl.Watch = &m
		case "schedule":
			m := json.RawMessage(raw)
			decl.Schedule = &m
		case "poll":
			decl.Poll = &pollDeclaration{}
			if err := json.Unmarshal(raw, decl.Poll); err != nil {
				return engine.Source{}, nil, fmt.Errorf("TriggerDefinition %s: poll: %w", typ, err)
			}
		}
	}
	run := &templateRun{client: d.Client, typ: typ, namespace: app.Namespace, app: app.Name, params: params}
	if feature.DefaultMutableFeatureGate.Enabled(features.AuthenticateApplication) {
		run.user = auth.GetUserInfoInAnnotation(&app.ObjectMeta)
	}
	switch {
	case count(decl.Watch != nil, decl.Poll != nil, decl.Schedule != nil) != 1:
		return engine.Source{}, nil, fmt.Errorf("TriggerDefinition %s must declare one of watch, poll or schedule", typ)
	case decl.Watch != nil:
		src, err := engine.ParseSource(engine.SourceTypeResourceWatcher, &runtime.RawExtension{Raw: *decl.Watch})
		if err != nil {
			return engine.Source{}, nil, fmt.Errorf("TriggerDefinition %s: watch: %w", typ, err)
		}
		switch ns := src.Resource.Namespace; ns {
		case "", app.Namespace:
		case DefinitionNamespace:
			// The objects there are KubeVela's own, so the Application sees
			// only what the definition outputs.
			run.hide = true
		default:
			return engine.Source{}, nil, fmt.Errorf("TriggerDefinition %s: watch: the namespace is the Application's or %s, not %s", typ, DefinitionNamespace, ns)
		}
		return src, run, nil
	case decl.Schedule != nil:
		src, err := engine.ParseSource(engine.SourceTypeCron, &runtime.RawExtension{Raw: *decl.Schedule})
		if err != nil {
			return engine.Source{}, nil, fmt.Errorf("TriggerDefinition %s: schedule: %w", typ, err)
		}
		return src, run, nil
	}
	poll := &engine.PollSource{Kind: typ, Target: pollTarget{run: run}}
	if decl.Poll.Interval != "" {
		iv, err := time.ParseDuration(decl.Poll.Interval)
		if err != nil {
			return engine.Source{}, nil, fmt.Errorf("TriggerDefinition %s: poll.interval: %w", typ, err)
		}
		if iv < MinPollInterval {
			return engine.Source{}, nil, fmt.Errorf("interval %s is below the minimum, %s", iv, MinPollInterval)
		}
		poll.Interval = iv
	}
	return engine.Source{Poll: poll}, nil, nil
}

// Schema lists the fields of typ's schema.
func (d DefinitionSources) Schema(ctx context.Context, typ string) ([]string, bool, error) {
	template, err := LoadTrigger(ctx, d.Client, typ)
	if err != nil {
		return nil, false, err
	}
	return schemaFields(ctx, template)
}

func schemaFields(ctx context.Context, template string) ([]string, bool, error) {
	v, err := TriggerCompiler.Get().CompileStringWithOptions(ctx, template+"\ncontext: _\nparameter: _\n", cuex.DisableResolveProviderFunctions{})
	if err != nil {
		return nil, false, err
	}
	s := v.LookupPath(cue.ParsePath("schema"))
	if !s.Exists() {
		return nil, false, nil
	}
	it, err := s.Fields(cue.Optional(true))
	if err != nil {
		return nil, false, fmt.Errorf("schema: %w", err)
	}
	var fields []string
	for it.Next() {
		fields = append(fields, it.Selector().Unquoted())
	}
	sort.Strings(fields)
	return fields, true, nil
}

// propertiesError names a required property left out as such, rather than
// as CUE's incomplete value.
func propertiesError(err error) error {
	var msgs []string
	for _, e := range cueerrors.Errors(err) {
		path := strings.TrimPrefix(strings.Join(e.Path(), "."), "parameter.")
		format, args := e.Msg()
		msg := fmt.Sprintf(format, args...)
		if strings.HasPrefix(msg, "incomplete value") {
			msgs = append(msgs, path+" is required")
			continue
		}
		msgs = append(msgs, path+": "+msg)
	}
	return fmt.Errorf("properties: %s", strings.Join(msgs, "; "))
}

func count(bs ...bool) int {
	n := 0
	for _, b := range bs {
		if b {
			n++
		}
	}
	return n
}

// templateRun runs one trigger's TriggerDefinition template, read again each
// time so a changed definition applies from the next event.
type templateRun struct {
	// built is the template compiled with its parameters, which each event's
	// context is filled into; guarded by mu, since a cue.Value is not safe to
	// share between goroutines.
	mu    sync.Mutex
	built *builtTemplate

	client    client.Client
	typ       string
	namespace string
	app       string
	params    map[string]interface{}
	// user is the Application's, under authentication: a Config outside its
	// namespace is read only as that user may.
	user user.Info
	// hide leaves the Application's filter and action only the output, for a
	// watch of vela-system.
	hide bool
}

var _ engine.Shaper = &templateRun{}

// rebuildEvery is how many events a built template serves before it is built
// again, since its CUE context keeps every field name it has seen.
const rebuildEvery = 1000

type builtTemplate struct {
	template string
	value    cue.Value
	// calls is whether the template imports a vela package, whose calls are
	// resolved for each event.
	calls bool
	used  int
}

// withEvent fills the template with an event's context c and hands it to
// read, which runs under mu since it reads the shared value.
func (r *templateRun) withEvent(ctx context.Context, c map[string]interface{}, read func(cue.Value) error) error {
	template, err := LoadTrigger(ctx, r.client, r.typ)
	if err != nil {
		return err
	}
	ctx = r.scope(ctx)
	r.mu.Lock()
	defer r.mu.Unlock()
	if b := r.built; b == nil || b.template != template || b.used >= rebuildEvery {
		v, err := TriggerCompiler.Get().CompileStringWithOptions(ctx, template+"\nparameter: _\ncontext: _\n",
			cuex.WithData("parameter", r.params), cuex.DisableResolveProviderFunctions{})
		if err != nil {
			return err
		}
		r.built = &builtTemplate{template: template, value: v, calls: strings.Contains(template, `"vela/`)}
	}
	r.built.used++
	v := r.built.value.FillPath(cue.ParsePath("context"), c)
	if r.built.calls {
		if v, err = TriggerCompiler.Get().Resolve(ctx, v); err != nil {
			return err
		}
	}
	if err := v.Err(); err != nil {
		return err
	}
	return read(v)
}

// scope is ctx as the template's provider calls are made in: the Application's
// namespace and, under authentication, its user.
func (r *templateRun) scope(ctx context.Context) context.Context {
	ctx = cuexregistry.WithNamespace(ctx, r.namespace)
	ctx = velaconfig.WithConsumerNamespace(ctx, r.namespace)
	if r.user != nil {
		ctx = velaconfig.WithConsumerUser(ctx, r.user)
	}
	return withActionScope(ctx, actionScope{client: r.client, namespace: r.namespace})
}

// eval runs the template with c as its context.
func (r *templateRun) eval(ctx context.Context, c map[string]interface{}) (cue.Value, error) {
	template, err := LoadTrigger(ctx, r.client, r.typ)
	if err != nil {
		return cue.Value{}, err
	}
	ctx = r.scope(ctx)
	// Declared, so both are filled into the built value rather than exported
	// to CUE text and parsed back.
	v, err := TriggerCompiler.Get().CompileStringWithOptions(ctx, template+"\nparameter: _\ncontext: _\n",
		cuex.WithData("parameter", r.params), cuex.WithData("context", c))
	if err != nil {
		return cue.Value{}, err
	}
	return v, v.Err()
}

// Shape runs the template over an event: fire, true unless the template
// says otherwise, and output.
func (r *templateRun) Shape(ctx context.Context, c map[string]interface{}) (engine.Shaped, error) {
	in := make(map[string]interface{}, len(c)+2)
	for k, v := range c {
		in[k] = v
	}
	in["appName"], in["namespace"] = r.app, r.namespace
	s := engine.Shaped{Fire: true, Hide: r.hide}
	err := r.withEvent(ctx, in, func(v cue.Value) error {
		var err error
		if f := v.LookupPath(cue.ParsePath("fire")); f.Exists() {
			if s.Fire, err = f.Bool(); err != nil {
				return fmt.Errorf("fire: %w", err)
			}
		}
		s.Output, err = output(v)
		return err
	})
	if err != nil {
		return engine.Shaped{}, err
	}
	return s, nil
}

func output(v cue.Value) (map[string]interface{}, error) {
	o := v.LookupPath(cue.ParsePath("output"))
	if !o.Exists() {
		return nil, nil
	}
	out := map[string]interface{}{}
	if err := o.Decode(&out); err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	return out, nil
}

// pollTarget polls by running the template; its output is what is compared.
// Polls are shared by triggers of one type, properties, namespace and user,
// since what a template may read depends on all four.
type pollTarget struct {
	run *templateRun
}

func (t pollTarget) Key() string {
	raw, _ := json.Marshal(t.run.params) // map keys are sorted
	key := []string{t.run.typ, t.run.namespace, string(raw)}
	if u := t.run.user; u != nil {
		groups := slices.Clone(u.GetGroups())
		slices.Sort(groups)
		key = append(key, u.GetName()+"/"+strings.Join(groups, ","))
	}
	return strings.Join(key, "|")
}

func (t pollTarget) Poll(ctx context.Context) (engine.PollResult, error) {
	v, err := t.run.eval(ctx, map[string]interface{}{"namespace": t.run.namespace})
	if err != nil {
		return engine.PollResult{}, err
	}
	out, err := output(v)
	if err != nil {
		return engine.PollResult{}, err
	}
	if out == nil {
		return engine.PollResult{}, fmt.Errorf("TriggerDefinition %s gave no output", t.run.typ)
	}
	state, err := json.Marshal(out)
	if err != nil {
		return engine.PollResult{}, err
	}
	return engine.PollResult{State: string(state), Data: out}, nil
}
