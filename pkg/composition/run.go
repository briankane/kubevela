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

package composition

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/parser"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
)

// intervalKey is where an entry's observed keeps the read interval last in
// force; it is not handed to the template.
const intervalKey = "interval"

// run answers vela/composition's calls for one function of one part.
type run struct {
	e         *Engine
	entry     *v1beta1.CompositionEntry
	placement Placement

	mu          sync.Mutex
	children    []v1beta1.CompositionChild
	results     map[string]*nodeResult
	waiting     bool
	waitMessage string
	conflicts   []Conflict
	// placements is context.placements, nil for a template that doesn't
	// read it.
	placements map[string]any
	// backoff collects the waits APIs asked this run's calls for.
	backoff callmode.Backoff
	// err is a Store failure inside a call, which fails the reconcile.
	err error
}

// rateLimited is how long the part waits for the API that asked its run to,
// and why, with ok false when none asked.
func (r *run) rateLimited() (wait time.Duration, message string, ok bool) {
	host, wait, ok := r.backoff.Asked()
	if !ok {
		return 0, "", false
	}
	if wait <= 0 {
		wait = DefaultRateLimitWait
	}
	// Whole seconds, rounded up, so the message reads as Retry-After does.
	wait = min((wait + time.Second - 1).Truncate(time.Second), MaxRateLimitWait)
	return wait, fmt.Sprintf("rate limited by %s, trying again in %s", host, wait), true
}

func newRun(e *Engine, entry *v1beta1.CompositionEntry, p Placement) *run {
	return &run{e: e, entry: entry, placement: p, results: map[string]*nodeResult{}}
}

// Component reconciles an inner part under this one's path.
func (r *run) Component(ctx context.Context, in *compprovider.ComponentParams) (*compprovider.ComponentReturns, error) {
	name := in.Params.Name
	r.mu.Lock()
	if _, seen := r.results[name]; seen {
		r.mu.Unlock()
		return nil, fmt.Errorf("#Component %q is asked for twice", name)
	}
	hubOnly := in.Params.HubOnly
	for _, c := range r.entry.Children {
		if c.Name == name && c.HubOnly != hubOnly {
			r.mu.Unlock()
			return nil, fmt.Errorf("%s: hubOnly can't change on a part that exists; stop asking for it first", name)
		}
	}
	r.results[name] = &nodeResult{}
	r.children = append(r.children, v1beta1.CompositionChild{Name: name, Type: in.Params.Type, Outputs: in.Params.Outputs, HubOnly: hubOnly})
	r.mu.Unlock()

	path := r.entry.Path + "/" + name
	var res *nodeResult
	var err error
	if hubOnly {
		res, err = r.e.askHub(ctx, path, in.Params.Type, in.Params.Properties, in.Params.Outputs, r.placement.Cluster)
	} else {
		res, err = r.e.reconcile(ctx, path, in.Params.Type, in.Params.Properties, in.Params.Outputs, r.placement)
	}
	if err != nil {
		r.mu.Lock()
		r.err = err
		r.mu.Unlock()
		return nil, err
	}
	r.mu.Lock()
	r.results[name] = res
	r.mu.Unlock()
	ret := compprovider.ComponentResult{Settled: res.Settled, Healthy: res.Healthy, Failed: res.Failed, Errs: res.Errs}
	if res.Settled {
		ret.Outputs = res.Outputs
		if ret.Outputs == nil {
			ret.Outputs = map[string]any{}
		}
	}
	return &compprovider.ComponentReturns{Returns: ret}, nil
}

// Wait holds the part unsettled while continue is false.
func (r *run) Wait(_ context.Context, in *compprovider.WaitParams) (*compprovider.WaitReturns, error) {
	if !in.Params.Continue {
		r.mu.Lock()
		r.waiting = true
		if r.waitMessage == "" {
			r.waitMessage = in.Params.Message
		}
		r.mu.Unlock()
	}
	return &compprovider.WaitReturns{}, nil
}

// Record keeps a record at once, replacing one of the same kind and id and
// keeping when it was first recorded.
func (r *run) Record(ctx context.Context, in *compprovider.RecordParams) (*compprovider.RecordReturns, error) {
	if s := in.Params.Secret; s != nil {
		if err := r.writeSecret(ctx, s); err != nil {
			return nil, err
		}
	}
	what := "#Record " + in.Params.Kind
	if field := r.e.secret.find(in.Params.Fields); field != "" {
		return nil, refuseSensitive(what+" fields", field)
	}
	if field := r.e.secret.find(in.Params.ID); field != "" {
		return nil, refuseSensitive(what+" id", field)
	}
	rec := v1beta1.CompositionRecord{Kind: in.Params.Kind, ID: rawOf(in.Params.ID), Fields: rawOf(in.Params.Fields), At: in.Params.At}
	if in.Params.Desired != nil {
		rec.Desired = hashOf(in.Params.Desired)
	}
	rec.RecordedAt = &metav1.Time{Time: r.e.now()}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entry.Records = keepRecord(r.entry.Records, rec, in.Params.Replaces)
	if err := r.e.Store.Save(ctx, r.entry); err != nil {
		// What the record names is already made: losing the record would
		// make it again next time.
		r.e.Unsaved.add(r.e.unsavedKey(r.entry.Path, r.entry.Cluster), unsavedRecord{record: rec, replaces: in.Params.Replaces})
		r.err = err
		return nil, err
	}
	return &compprovider.RecordReturns{}, nil
}

// Forget drops a record and keeps the entry at once. A record is forgotten
// when what it named ended without making anything, so the create key goes
// with it.
func (r *run) Forget(ctx context.Context, in *compprovider.ForgetParams) (*compprovider.ForgetReturns, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entry.Records = dropRecord(r.entry.Records, in.Params.Kind, in.Params.ID)
	// What the key asked for ended without making anything.
	r.entry.CreateKey = ""
	if err := r.e.Store.Save(ctx, r.entry); err != nil {
		r.err = err
		return nil, err
	}
	return &compprovider.ForgetReturns{}, nil
}

// dropRecord is records without the one of kind and id, or without every
// record of kind when id is nil.
func dropRecord(records []v1beta1.CompositionRecord, kind string, id map[string]any) []v1beta1.CompositionRecord {
	raw := rawOf(id)
	kept := records[:0:0]
	for _, rec := range records {
		if rec.Kind != kind || (id != nil && !sameJSON(rec.ID, raw)) {
			kept = append(kept, rec)
		}
	}
	return kept
}

// Claim refuses a change to an object another placement of the same part
// recorded first while wanting something else; placements that want the
// same share it. The refusal is kept as a conflict, which holds this part.
func (r *run) Claim(_ context.Context, in *compprovider.ClaimParams) (*compprovider.ClaimReturns, error) {
	want := hashOf(in.Params.Desired)
	r.mu.Lock()
	defer r.mu.Unlock()
	mine := recordAt(r.entry.Records, in.Params.Kind, in.Params.At)
	for _, other := range r.e.Store.List() {
		if other.Path != r.entry.Path || other.Cluster == r.entry.Cluster {
			continue
		}
		theirs := recordAt(other.Records, in.Params.Kind, in.Params.At)
		if theirs == nil || theirs.Desired == "" || theirs.Desired == want {
			continue
		}
		if mine != nil && recordedFirst(mine, r.entry.Cluster, theirs, other.Cluster) {
			continue
		}
		r.conflicts = append(r.conflicts, Conflict{Path: r.entry.Path, Cluster: r.entry.Cluster, Holder: other.Cluster,
			Kind: in.Params.Kind, At: in.Params.At})
		return &compprovider.ClaimReturns{Returns: compprovider.ClaimResult{OK: false}}, nil
	}
	return &compprovider.ClaimReturns{Returns: compprovider.ClaimResult{OK: true}}, nil
}

// recordAt is the record of kind read at at, nil when there is none.
func recordAt(records []v1beta1.CompositionRecord, kind, at string) *v1beta1.CompositionRecord {
	if at == "" {
		return nil
	}
	for i := range records {
		if records[i].Kind == kind && records[i].At == at {
			return &records[i]
		}
	}
	return nil
}

// recordedFirst is whether a, held at cluster ca, was recorded before b at
// cb; the cluster name decides a tie, so every reconcile agrees.
func recordedFirst(a *v1beta1.CompositionRecord, ca string, b *v1beta1.CompositionRecord, cb string) bool {
	switch {
	case a.RecordedAt == nil:
		return false
	case b.RecordedAt == nil:
		return true
	case !a.RecordedAt.Equal(b.RecordedAt):
		return a.RecordedAt.Before(b.RecordedAt)
	}
	return ca < cb
}

// hashOf is a short hash of v's JSON, keys sorted.
func hashOf(v any) string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

// run compiles one of the template's functions with context and parameter
// filled in, its calls answered by r.
func (e *Engine) run(ctx context.Context, r *run, def *Definition, fn string, properties map[string]any, entry *v1beta1.CompositionEntry) (cue.Value, error) {
	records := []map[string]any{}
	for _, rec := range entry.Records {
		records = append(records, map[string]any{"kind": rec.Kind, "id": mapOf(rec.ID), "fields": mapOf(rec.Fields)})
	}
	// A part adopting reads what the id names as if it had recorded it, and
	// changes nothing until its own #Record keeps it.
	var adopt *Adopt
	if fn == "#apply" {
		adopt = e.Drift.adopting(entry)
	}
	if adopt != nil {
		records = append(records, map[string]any{"kind": adopt.Kind, "id": adopt.ID, "fields": map[string]any{}})
	}
	c := map[string]any{
		"name": lastSegment(entry.Path), "path": entry.Path,
		"namespace": r.placement.Namespace, "cluster": r.placement.Cluster,
		"appName": e.App.Name, "appNamespace": e.App.Namespace,
		"records":     records,
		"observeOnly": e.Drift.observes() || adopt != nil,
	}
	if entry.CreateKey != "" {
		c["createKey"] = entry.CreateKey
	}
	if r.placements != nil {
		c["placements"] = r.placements
	}
	if o := contextObserved(mapOf(entry.Observed)); o != nil {
		c["observed"] = o
	}
	if properties == nil {
		properties = map[string]any{}
	}
	cj, err := json.Marshal(c)
	if err != nil {
		return cue.Value{}, err
	}
	pj, err := json.Marshal(properties)
	if err != nil {
		return cue.Value{}, err
	}
	src := fmt.Sprintf("%s\ncontext: %s\nparameter: %s\nrun: %s\n", def.Template, cj, pj, fn)
	ctx = compprovider.WithIgnore(compprovider.WithEngine(ctx, r), e.Drift.Ignore)
	ctx = callmode.WithBackoff(ctx, &r.backoff)
	if fn != "#read" {
		// A plan counts what #apply and #delete would change; #read changes nothing.
		ctx = callmode.WithPart(ctx, partKey(entry.Path, entry.Cluster))
	}
	if callmode.From(ctx).Plan == nil {
		switch {
		case e.Drift.observes():
			ctx = callmode.With(ctx, callmode.Mode{ReadOnly: observeOnly})
		case adopt != nil:
			ctx = callmode.With(ctx, callmode.Mode{ReadOnly: adoptOnly})
		}
	}
	if e.RunScope != nil {
		ctx = e.RunScope(ctx, def)
	}
	v, err := e.Compiler.CompileString(ctx, src)
	if err != nil {
		return cue.Value{}, err
	}
	out := v.LookupPath(pathOf("run"))
	if err := out.Err(); err != nil {
		return cue.Value{}, err
	}
	return out, nil
}

// decodeErrs reads errs, treating one not yet concrete as none: a part
// waiting on another has nothing to report yet.
func decodeErrs(v cue.Value) []string {
	var errs []string
	if ev := v.LookupPath(pathOf("errs")); ev.Exists() {
		_ = ev.Decode(&errs)
	}
	return errs
}

// judge runs the status rules over what #read kept.
func judge(def *Definition, observed, outputs map[string]any) (healthy, failed bool, message string, err error) {
	if outputs == nil {
		outputs = map[string]any{}
	}
	cj, err := json.Marshal(map[string]any{"observed": observed, "outputs": outputs})
	if err != nil {
		return false, false, "", err
	}
	healthy, _ = observed["exists"].(bool)
	if def.HealthPolicy != "" {
		v := cuecontext.New().CompileString("context: " + string(cj) + "\n" + def.HealthPolicy)
		if err := v.LookupPath(pathOf("isHealth")).Decode(&healthy); err != nil {
			return false, false, "", fmt.Errorf("healthPolicy: %w", err)
		}
		if f := v.LookupPath(pathOf("failed")); f.Exists() {
			_ = f.Decode(&failed)
		}
	}
	if def.CustomStatus != "" {
		v := cuecontext.New().CompileString("context: " + string(cj) + "\n" + def.CustomStatus)
		_ = v.LookupPath(pathOf("message")).Decode(&message)
	}
	return healthy && !failed, failed, message, nil
}

// contextObserved is an entry's observed as the template reads it.
func contextObserved(observed map[string]any) map[string]any {
	if observed == nil {
		return nil
	}
	out := map[string]any{}
	for k, v := range observed {
		if k != intervalKey {
			out[k] = v
		}
	}
	return out
}

// TemplateFields names a template's top-level fields, from its syntax alone;
// nil when it does not parse.
func TemplateFields(tmpl string) map[string]bool {
	f, err := parser.ParseFile("template", tmpl)
	if err != nil {
		return nil
	}
	fields := map[string]bool{}
	for _, d := range f.Decls {
		if field, ok := d.(*ast.Field); ok {
			if name, _, err := ast.LabelName(field.Label); err == nil {
				fields[name] = true
			}
		}
	}
	return fields
}

// sameJSON compares two raw values whatever their key order.
func sameJSON(a, b *runtime.RawExtension) bool {
	ja, _ := json.Marshal(mapOf(a))
	jb, _ := json.Marshal(mapOf(b))
	return bytes.Equal(ja, jb)
}

func pathOf(p string) cue.Path { return cue.ParsePath(p) }

func rawOf(v any) *runtime.RawExtension {
	if v == nil {
		return nil
	}
	if m, ok := v.(map[string]any); ok && m == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return &runtime.RawExtension{Raw: b}
}

func mapOf(r *runtime.RawExtension) map[string]any {
	if r == nil || len(r.Raw) == 0 {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal(r.Raw, &m); err != nil {
		return nil
	}
	return m
}
