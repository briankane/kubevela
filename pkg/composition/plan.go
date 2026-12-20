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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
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
}

// Hash is the hash a pinned plan is approved by: the same changes plan the
// same hash, whatever their order. A plan with no changes has none.
func (p *PlanResult) Hash() string {
	if len(p.Changes) == 0 {
		return ""
	}
	b, _ := json.Marshal(p.Changes)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

func partKey(path, cluster string) string { return path + "@" + cluster }

// Plan reports what reconciling a component at a placement would change,
// changing nothing: calls that would change something are recorded rather
// than sent and answered as the API would on success, reads are sent, and
// the engine's state is a copy. A part waiting on what only an apply makes
// is named in Waiting, and what follows it is not planned.
//
// The engine's compiler must hold the guarded vela/http, which is what
// honours the plan: any other sends the calls.
func (e *Engine) Plan(ctx context.Context, name, typ string, properties map[string]any, p Placement) (*PlanResult, error) {
	pe, before, plan := e.planner()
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
	return res, nil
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
			if child := e.Store.Get(entry.Path+"/"+c.Name, entry.Cluster); child != nil && !child.Settled {
				leaf = false
			}
		}
		if !leaf {
			continue
		}
		switch {
		case planned[partKey(entry.Path, entry.Cluster)]:
			out = append(out, entry.Path+": what follows needs the API's answer to the change, known after apply")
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
		if child := store.Get(root.Path+"/"+c.Name, root.Cluster); child != nil && unsettledAnywhere(store, child) {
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
	}{FormatVersion: "1.2", ResourceChanges: []rc{}}
	for _, p := range plans {
		for i := range p.Changes {
			c := p.Changes[i]
			out.ResourceChanges = append(out.ResourceChanges, rc{Address: Address(app, c), Mode: "managed", Type: c.Type,
				Name: lastSegment(c.Path), Change: change{Actions: []string{c.Action}}, Vela: &c})
		}
	}
	return json.MarshalIndent(out, "", "  ")
}

// AnnotationPlanPrefix, followed by a component's name, is the Application
// annotation pinning that component to an approved plan: one
// <cluster>=<hash> per placement, comma separated, the hub as local. While
// it is set, the controller plans before it applies and holds a placement
// whose plan has changes with any other hash.
const AnnotationPlanPrefix = "plan.composition.oam.dev/"

// PlanAnnotation is the annotation value approving plans, by cluster.
func PlanAnnotation(plans map[string]*PlanResult) string {
	clusters := make([]string, 0, len(plans))
	for c := range plans {
		clusters = append(clusters, c)
	}
	sort.Strings(clusters)
	parts := make([]string, 0, len(clusters))
	for _, c := range clusters {
		parts = append(parts, clusterName(c)+"="+plans[c].Hash())
	}
	return strings.Join(parts, ",")
}

// ApprovedPlan is the hash approved for comp at cluster, and whether comp is
// pinned at all. A pinned component with no hash for a cluster may change
// nothing there.
func ApprovedPlan(annotations map[string]string, comp, cluster string) (string, bool) {
	v, ok := annotations[AnnotationPlanPrefix+comp]
	if !ok {
		return "", false
	}
	for _, part := range strings.Split(v, ",") {
		if c, hash, ok := strings.Cut(strings.TrimSpace(part), "="); ok && c == clusterName(cluster) {
			return hash, true
		}
	}
	return "", true
}

// PlanChanged is a placement held because its plan is not the one approved.
type PlanChanged struct {
	Path, Cluster, Approved, Planned string
	// Plan is what the placement would do, the plan whose hash is Planned.
	Plan *PlanResult
}

// Message names the placement and both hashes.
func (p PlanChanged) Message() string {
	approved := p.Approved
	if approved == "" {
		approved = "no changes"
	}
	return fmt.Sprintf("%s at %s would make changes that were not approved (approved %s, planned %s): vela status shows what it would change, vela approve approves it",
		p.Path, clusterName(p.Cluster), approved, p.Planned)
}
