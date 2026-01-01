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
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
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
	// Reason is why it is forgotten, where that is not its drift policy.
	Reason string `json:"reason,omitempty"`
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
	// Migrations are the parts that change type, each migrated by an
	// Operation before Changes has what it says of them.
	Migrations []PlannedMigration `json:"migrations,omitempty"`
	// Removals are the parts that go once an Operation has run.
	Removals []PlannedRemoval `json:"removals,omitempty"`

	// entries are the component's at the placement as the plan leaves them,
	// for PlanRetired.
	entries []v1beta1.CompositionEntry
	cluster string
}

// PlannedMigration is a part that an Operation migrates to another type.
type PlannedMigration struct {
	Path    string `json:"path"`
	Cluster string `json:"cluster,omitempty"`
	From    string `json:"from"`
	To      string `json:"to"`
	// Template is the OperationTemplate that migrates it.
	Template string `json:"template,omitempty"`
}

// PlannedRemoval is a part that an Operation runs for before it is deleted.
type PlannedRemoval struct {
	Path    string `json:"path"`
	Cluster string `json:"cluster,omitempty"`
	Type    string `json:"type"`
	// Template is the OperationTemplate that holds it.
	Template string `json:"template,omitempty"`
	// Refused is why no Operation can run, which keeps the part.
	Refused string `json:"refused,omitempty"`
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
	if _, err := pe.pruneDroppedOf(ctx, func(part v1beta1.CompositionEntry) bool {
		if len(part.Asks) > 0 {
			// PlanPrune has one that was dropped before, which is no placement's.
			return componentOf(part.Path) == name && !isDropped(before[partKey(part.Path, part.Cluster)])
		}
		return componentOf(part.Path) == name && Cluster(part.Cluster) == p.Cluster
	}); err != nil {
		return nil, err
	}
	retired := pe.Store.Retired()
	for _, entry := range retired {
		// What it was is not updated to what it is: PlanRetired has it.
		if e.retiredIn(&entry) == nil {
			delete(before, partKey(entry.Path, entry.Cluster))
		}
	}
	res := pe.changes(before, plan)
	res.cluster = p.Cluster
	for _, entry := range append(pe.Store.List(), retired...) {
		if componentOf(entry.Path) == name && Cluster(entry.Cluster) == p.Cluster {
			res.entries = append(res.entries, entry)
		}
	}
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
// would do, as Prune would, changing nothing. One that keep holds for is let
// go of instead, since its migration to another type says so.
func (e *Engine) PlanPrune(ctx context.Context, wanted, keep func(entry v1beta1.CompositionEntry) bool) (*PlanResult, error) {
	pe, before, plan := e.planner()
	ctx = callmode.With(ctx, callmode.Mode{Plan: plan})
	for _, entry := range pe.Store.List() {
		if resourcetracker.IsPart(entry) || wanted != nil && wanted(entry) || keep == nil || !keep(entry) {
			continue
		}
		if err := pe.LetGo(ctx, entry.Path, entry.Cluster, releaseNothing); err != nil {
			return nil, err
		}
	}
	left := keysOf(pe.Store.List())
	if _, err := pe.Prune(ctx, wanted); err != nil {
		return nil, err
	}
	if _, err := pe.pruneDroppedOf(ctx, func(part v1beta1.CompositionEntry) bool { return len(part.Asks) > 0 }); err != nil {
		return nil, err
	}
	res := pe.changes(before, plan)
	for i := range res.Changes {
		if c := &res.Changes[i]; !left[partKey(c.Path, c.Cluster)] {
			c.Action, c.Reason = ActionForget, migrationKeeps
		}
	}
	return res, nil
}

// migrationKeeps is why a plan forgets what a component of another type made.
const migrationKeeps = "its migration keeps it"

func keysOf(entries []v1beta1.CompositionEntry) map[string]bool {
	keys := map[string]bool{}
	for _, entry := range entries {
		keys[partKey(entry.Path, entry.Cluster)] = true
	}
	return keys
}

func releaseNothing(context.Context, []common.ClusterObjectReference) error { return nil }

// PlanRetired reports what becomes of what component, and each part of it that
// is migrated, was before it was of another type, once plans, which are the
// component's own at each placement, are applied: PruneRetired deletes it, or
// it is let go of where keep holds, and so does a hub-only part that nothing
// asks for then. It changes nothing.
func (e *Engine) PlanRetired(ctx context.Context, component string, plans []*PlanResult, keep func(was v1beta1.CompositionEntry) bool) (*PlanResult, error) {
	pe, _, plan := e.planner()
	store := NewMemoryStore()
	planned := map[string]bool{}
	for _, p := range plans {
		planned[p.cluster] = true
		for i := range p.entries {
			_ = store.Save(ctx, &p.entries[i])
		}
	}
	for _, entry := range append(e.Store.List(), e.Store.Retired()...) {
		if componentOf(entry.Path) != component || !planned[Cluster(entry.Cluster)] {
			_ = store.Save(ctx, &entry)
		}
	}
	pe.Store = store
	res := &PlanResult{Changes: []Change{}}
	ctx = callmode.With(ctx, callmode.Mode{Plan: plan})
	// A hub-only part that the planned type has as another is replaced by the
	// last placement to change, which no placement's own plan gets to.
	for _, hub := range store.List() {
		if len(hub.Asks) == 0 || componentOf(hub.Path) != component {
			continue
		}
		wanted := slices.ContainsFunc(store.List(), func(e v1beta1.CompositionEntry) bool {
			return strings.HasPrefix(hub.Path, e.Path+"/") && slices.ContainsFunc(e.Children, func(c v1beta1.CompositionChild) bool {
				return c.HubOnly && e.Path+"/"+c.Name == hub.Path
			})
		})
		as, waits, err := pe.replaces(ctx, &hub, "")
		if err != nil {
			return nil, err
		}
		if wanted && as != "" && len(waits) == 0 {
			if err := pe.setAside(ctx, &hub, as); err != nil {
				return nil, err
			}
		}
	}
	current := store.List()
	var was, kept []v1beta1.CompositionEntry
	for _, entry := range store.Retired() {
		if componentOf(entry.Path) != component {
			continue
		}
		was = append(was, entry)
		if (entry.Path == component || pe.Replaced(entry)) && keep(entry) {
			kept = append(kept, entry)
			if err := pe.OfRetired(entry.Retired).LetGo(ctx, entry.Path, entry.Cluster, releaseNothing); err != nil {
				return nil, err
			}
		}
	}
	left := keysOf(store.List())
	pruned, err := pe.PruneRetired(ctx, func(entry v1beta1.CompositionEntry) bool { return componentOf(entry.Path) != component })
	if err != nil {
		return nil, err
	}
	for _, held := range pruned.Held {
		res.Errors = append(res.Errors, held.Path+": "+strings.Join(held.Errs, "; "))
	}
	calls := map[string][]callmode.Call{}
	for _, c := range plan.Calls() {
		calls[c.Part] = append(calls[c.Part], c)
	}
	goes := func(entry v1beta1.CompositionEntry, kept bool) {
		c := Change{Path: entry.Path, Cluster: entry.Cluster, Type: entry.Type, Action: ActionDelete, Calls: calls[partKey(entry.Path, entry.Cluster)]}
		switch {
		case kept:
			c.Action, c.Reason = ActionForget, migrationKeeps
		case entry.Orphan && len(entry.Records) > 0:
			c.Action = ActionForget
		}
		res.Changes = append(res.Changes, c)
	}
	for _, entry := range was {
		goes(entry, slices.ContainsFunc(kept, func(of v1beta1.CompositionEntry) bool {
			return entry.Retired == of.Retired && (entry.Path == of.Path || strings.HasPrefix(entry.Path, of.Path+"/"))
		}))
	}
	after := keysOf(store.List())
	for _, entry := range current {
		if key := partKey(entry.Path, entry.Cluster); !after[key] {
			goes(entry, !left[key])
		}
	}
	sortChanges(res.Changes)
	return res, nil
}

// retiredIn is entry as e's store has it retired already, or nil.
func (e *Engine) retiredIn(entry *v1beta1.CompositionEntry) *v1beta1.CompositionEntry {
	return retiredStore{Store: e.Store, as: entry.Retired}.Get(entry.Path, entry.Cluster)
}

func sortChanges(changes []Change) {
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Path != changes[j].Path {
			return changes[i].Path < changes[j].Path
		}
		return changes[i].Cluster < changes[j].Cluster
	})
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
	for _, entry := range e.Store.Retired() {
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
	sortChanges(res.Changes)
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
