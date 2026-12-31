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
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
)

// Plan actions, as terraform show -json spells them.
const (
	ActionCreate = "create"
	ActionUpdate = "update"
	ActionDelete = "delete"
	// ActionForget drops the record and leaves the object, as a drift
	// policy with deletion: orphan does.
	ActionForget = "forget"
)

// Change is what a plan found one part would do.
type Change struct {
	// Path, Cluster and Type name the part.
	Path    string `json:"path"`
	Cluster string `json:"cluster,omitempty"`
	Type    string `json:"type"`
	Action  string `json:"action"`
	// Fields are the parameters found changed, for an update.
	Fields []string `json:"fields,omitempty"`
	// Calls are what would be sent; a plain part has none.
	Calls []callmode.Call `json:"calls,omitempty"`
}

// PlanResult is what a component would do at one placement, or what
// removing components would.
type PlanResult struct {
	Changes []Change `json:"changes"`
	// Waiting names what the plan could not see past, because a part waits
	// on something only the apply makes (a database becoming healthy).
	Waiting []string `json:"waiting,omitempty"`
	// Errors names what failed, which no apply of this plan would answer: a
	// Config that is not there, an API that refused a read.
	Errors []string `json:"errors,omitempty"`
}

func partKey(path, cluster string) string { return path + "@" + cluster }

// Plan reports what reconciling a component at a placement would change,
// changing nothing: calls that would change something are recorded rather
// than sent and answered as the API would on success, every #read is sent
// whenever it last ran, and the engine's state is a copy. A part waiting on what only an apply makes
// is named in Waiting, and what follows it is not planned.
//
// The engine's compiler must hold the guarded vela/http, which is what
// honours the plan: any other sends the calls.
func (e *Engine) Plan(ctx context.Context, name, typ string, properties map[string]any, p Placement) (*PlanResult, error) {
	p.Cluster = Cluster(p.Cluster)
	pe, before, plan := e.planner()
	unanswered := map[string]string{}
	pe.unanswered = func(path, _, message string) { unanswered[path] = message }
	ctx = callmode.With(ctx, callmode.Mode{Plan: plan})
	r, err := pe.Reconcile(ctx, name, typ, properties, p)
	if err != nil {
		return nil, err
	}
	// A read that finds drift unsettles the part without changing anything;
	// the next reconcile is what would correct it.
	if root := pe.Store.Get(name, p.Cluster); len(plan.Calls()) == 0 && root != nil && unsettledAnywhere(pe.Store, root) {
		if r, err = pe.Reconcile(ctx, name, typ, properties, p); err != nil {
			return nil, err
		}
	}
	res := pe.changes(before, plan)
	res.Waiting = pe.waiting(plan)
	if len(res.Waiting) == 0 && !r.Settled && r.Message != "" {
		res.Waiting = []string{r.Message}
	}
	res.Errors = pe.failures(name, p.Cluster, r.Errs, plan)
	// A part whose call went unanswered is not known to be unchanged.
	for _, path := range slices.Sorted(maps.Keys(unanswered)) {
		if plannedUnder(plan, p.Cluster, path) {
			continue
		}
		line := path + ": " + unanswered[path]
		if !slices.Contains(res.Waiting, line) {
			res.Waiting = append(res.Waiting, line)
		}
		if !slices.Contains(res.Errors, line) {
			res.Errors = append(res.Errors, line)
		}
	}
	return res, nil
}

// failures are errs, as the root at path reports them, each named by the part
// it is from. One from a part that made a planned call, or has a part that
// did, is left out: what it lacks may be what that call returns.
func (e *Engine) failures(path, cluster string, errs []string, plan *callmode.Plan) []string {
	var out []string
	for _, msg := range errs {
		at := path
		for {
			child, rest, ok := strings.Cut(msg, ": ")
			if !ok || e.Store.Get(at+"/"+child, cluster) == nil {
				break
			}
			at, msg = at+"/"+child, rest
		}
		if !plannedUnder(plan, cluster, at) {
			out = append(out, at+": "+msg)
		}
	}
	return out
}

// plannedUnder is whether the part at, or one of its parts, made a planned call.
func plannedUnder(plan *callmode.Plan, cluster, at string) bool {
	for _, c := range plan.Calls() {
		if part := strings.TrimSuffix(c.Part, "@"+cluster); part == at || strings.HasPrefix(part, at+"/") {
			return true
		}
	}
	return false
}

// knownAfterApply is why a plan stops at a part it did plan.
const knownAfterApply = "what follows needs the API's answer to the change, known after apply"

// Unplanned are the parts of Waiting nothing could be planned for, which leaves out those a planned change will answer.
func (p *PlanResult) Unplanned() []string {
	var out []string
	for _, w := range p.Waiting {
		if !strings.HasSuffix(w, ": "+knownAfterApply) {
			out = append(out, w)
		}
	}
	return out
}

// waiting names where the plan stopped: each unsettled part none of whose
// parts is unsettled too. One that made a planned call stopped on what the
// call returns, which only the apply learns: an identity the server assigns,
// or what a read shows once a change is made.
func (e *Engine) waiting(plan *callmode.Plan) []string {
	planned := map[string]bool{}
	for _, c := range plan.Calls() {
		planned[c.Part] = true
	}
	var out []string
	for _, entry := range e.Store.List() {
		if entry.Settled {
			continue
		}
		leaf := true
		for _, c := range entry.Children {
			if child := e.Store.Get(entry.Path+"/"+c.Name, clusterOf(&entry, c)); child != nil && !child.Settled {
				leaf = false
			}
		}
		if !leaf {
			continue
		}
		switch {
		case planned[partKey(entry.Path, entry.Cluster)]:
			out = append(out, entry.Path+": "+knownAfterApply)
		case entry.Message != "":
			out = append(out, entry.Path+": "+entry.Message)
		}
	}
	sort.Strings(out)
	return out
}

// PlanPrune reports what deleting the components wanted does not hold for
// would do, as Prune would, changing nothing.
func (e *Engine) PlanPrune(ctx context.Context, wanted func(entry v1beta1.CompositionEntry) bool) (*PlanResult, error) {
	pe, before, plan := e.planner()
	ctx = callmode.With(ctx, callmode.Mode{Plan: plan})
	if _, err := pe.Prune(ctx, wanted); err != nil {
		return nil, err
	}
	return pe.changes(before, plan), nil
}

// planner is a copy of e on a copy of its store, writing no Secrets and
// dispatching nothing, with the entries as they were before.
func (e *Engine) planner() (*Engine, map[string]v1beta1.CompositionEntry, *callmode.Plan) {
	store := NewMemoryStore()
	before := map[string]v1beta1.CompositionEntry{}
	for _, entry := range e.Store.List() {
		entry := entry
		before[partKey(entry.Path, entry.Cluster)] = entry
		_ = store.Save(context.Background(), &entry)
	}
	pe := *e
	pe.Store, pe.Secrets, pe.secret = store, planSecrets{}, nil
	pe.readAlways = true
	pp := &planPlain{inner: e.Plain}
	pe.Plain = pp
	return &pe, before, &callmode.Plan{}
}

// changes compares the planner's store with before and reads the calls each
// part would make.
func (e *Engine) changes(before map[string]v1beta1.CompositionEntry, plan *callmode.Plan) *PlanResult {
	byPart := map[string][]callmode.Call{}
	for _, c := range plan.Calls() {
		byPart[c.Part] = append(byPart[c.Part], c)
	}
	after := map[string]v1beta1.CompositionEntry{}
	for _, entry := range e.Store.List() {
		after[partKey(entry.Path, entry.Cluster)] = entry
	}
	pp, _ := e.Plain.(*planPlain)
	res := &PlanResult{Changes: []Change{}}
	keys := map[string]bool{}
	for k := range before {
		keys[k] = true
	}
	for k := range after {
		keys[k] = true
	}
	for k := range keys {
		b, had := before[k]
		a, has := after[k]
		entry := a
		if !has {
			entry = b
		}
		c := Change{Path: entry.Path, Cluster: entry.Cluster, Type: entry.Type, Calls: byPart[k]}
		dispatched := pp != nil && pp.applied(k)
		switch {
		case had && !has && b.Orphan && len(b.Records) > 0:
			c.Action = ActionForget
		case had && !has:
			c.Action = ActionDelete
		case changesSomething(c.Calls) || dispatched:
			c.Action = ActionUpdate
			if !had || (len(b.Records) == 0 && len(b.Objects) == 0) {
				c.Action = ActionCreate
			} else {
				c.Fields = plan.Fields(k)
			}
		default:
			continue
		}
		res.Changes = append(res.Changes, c)
	}
	sort.Slice(res.Changes, func(i, j int) bool {
		if res.Changes[i].Path != res.Changes[j].Path {
			return res.Changes[i].Path < res.Changes[j].Path
		}
		return res.Changes[i].Cluster < res.Changes[j].Cluster
	})
	return res
}

// unsettledAnywhere is whether root or a part under it is unsettled.
func unsettledAnywhere(store Store, root *v1beta1.CompositionEntry) bool {
	if !root.Settled {
		return true
	}
	for _, c := range root.Children {
		if child := store.Get(root.Path+"/"+c.Name, clusterOf(root, c)); child != nil && unsettledAnywhere(store, child) {
			return true
		}
	}
	return false
}

func changesSomething(calls []callmode.Call) bool {
	for _, c := range calls {
		if callmode.Changes(c.Method) && c.Method != http.MethodDelete {
			return true
		}
	}
	return false
}

// planSecrets writes nothing.
type planSecrets struct{}

func (planSecrets) Write(context.Context, Placement, SecretOwner, string, map[string]string) error {
	return nil
}

func (planSecrets) Delete(context.Context, Placement, SecretOwner, string) error { return nil }

// planPlain dispatches nothing: a plain part a plan reaches is one whose
// inputs changed, so it would be applied, and is reported healthy so what
// follows it is planned too. Its health checks go to the real renderer.
type planPlain struct {
	inner Plain
	mu    sync.Mutex
	parts map[string]bool
}

func (p *planPlain) applied(key string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.parts[key]
}

func (p *planPlain) Apply(_ context.Context, c PlainComponent) (*PlainResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.parts == nil {
		p.parts = map[string]bool{}
	}
	p.parts[partKey(c.Path, c.Placement.Cluster)] = true
	return &PlainResult{Healthy: true, Message: "planned"}, nil
}

func (p *planPlain) Check(ctx context.Context, c PlainComponent, objects []common.ClusterObjectReference) (*PlainResult, error) {
	if p.inner == nil {
		return &PlainResult{Healthy: true}, nil
	}
	return p.inner.Check(ctx, c, objects)
}

func (p *planPlain) Delete(context.Context, []common.ClusterObjectReference) error { return nil }

// Address is how a change is named in terraform show -json's shape:
// <app>.<path>, with [<cluster>] for a placement other than the hub.
func Address(app string, c Change) string {
	a := app + "." + strings.ReplaceAll(c.Path, "/", ".")
	if c.Cluster != "" && c.Cluster != "local" {
		a += "[\"" + c.Cluster + "\"]"
	}
	return a
}

// TerraformJSON is the plan in the shape of terraform show -json, so policy
// tools that read Terraform plans (conftest, checkov, Infracost) read it:
// one resource_changes entry per change, the calls and fields under vela.
func TerraformJSON(app string, plans ...*PlanResult) ([]byte, error) {
	type change struct {
		Actions []string `json:"actions"`
	}
	type rc struct {
		Address string  `json:"address"`
		Mode    string  `json:"mode"`
		Type    string  `json:"type"`
		Name    string  `json:"name"`
		Change  change  `json:"change"`
		Vela    *Change `json:"vela"`
	}
	out := struct {
		FormatVersion   string `json:"format_version"`
		ResourceChanges []rc   `json:"resource_changes"`
		// Complete is false where the plan could not see everything, as Terraform has it: more may change.
		Complete bool `json:"complete"`
	}{FormatVersion: "1.2", ResourceChanges: []rc{}, Complete: true}
	for _, p := range plans {
		out.Complete = out.Complete && len(p.Waiting) == 0
		for i := range p.Changes {
			c := p.Changes[i]
			out.ResourceChanges = append(out.ResourceChanges, rc{Address: Address(app, c), Mode: "managed", Type: c.Type,
				Name: lastSegment(c.Path), Change: change{Actions: []string{c.Action}}, Vela: &c})
		}
	}
	return json.MarshalIndent(out, "", "  ")
}
