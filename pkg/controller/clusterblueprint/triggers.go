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

package clusterblueprint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"k8s.io/client-go/dynamic"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// The labels on an Operation that a trigger started: what it is for, by kind, and the plane and name of the trigger.
const (
	LabelTriggerCluster        = "cluster.oam.dev/cluster"
	LabelTriggerInfrastructure = fleet.LabelOperationInfrastructure
	LabelTrigger               = fleet.LabelOperationTrigger
)

const (
	// quietFor is how long an object has to be left alone before a change to it fires a trigger.
	quietFor = 10 * time.Second
	// triggerHistory is how many firings a status keeps.
	triggerHistory = 5
	// writeEvery is how often the statuses of triggers that fired are written.
	writeEvery = time.Second
	// longestName is the longest an Operation's name is, as a label holds no more.
	longestName = 63
)

// triggerValues are the parts of a plane's triggers that may hold expressions. A filter's $( ) is CEL.
func triggerValues(spec v1beta1.ClusterPlaneSpec) []any {
	var out []any
	for _, t := range spec.Triggers {
		out = append(out, t.Source.Properties, t.Operation.Parameters)
	}
	return out
}

// triggersProblem says what is wrong with the triggers of a plane as written.
func triggersProblem(spec v1beta1.ClusterPlaneSpec) error {
	seen := map[string]bool{}
	for _, t := range spec.Triggers {
		if seen[t.Name] {
			return fmt.Errorf("trigger %s is declared twice", t.Name)
		}
		seen[t.Name] = true
		if err := triggerProblem(t); err != nil {
			return fmt.Errorf("trigger %s: %w", t.Name, err)
		}
	}
	return nil
}

func triggerProblem(t v1beta1.ClusterPlaneTrigger) error {
	values, err := json.Marshal([]any{t.Source.Properties, t.Operation.Parameters})
	if err != nil {
		return err
	}
	if found := sourceLike.Find(values); found != nil {
		return fmt.Errorf("%s can't be read in a trigger, since an Operation's parameters are not kept secret", found)
	}
	props, err := json.Marshal(t.Source.Properties)
	if err != nil {
		return err
	}
	paths, err := tenancy.Expressions(t.Source.Properties)
	if err != nil {
		return err
	}
	if len(paths) > 0 && t.Source.Type == v1beta1.PlaneTriggerSchedule {
		// It is known for each cluster only.
		props = []byte(`{"schedule":"* * * * *"}`)
	}
	_, err = planeTrigger(t, "any", &runtime.RawExtension{Raw: props}, engine.ActionFunc(func(context.Context, engine.Event) error { return nil }))
	return err
}

// planeTrigger is t for the engine, with its source's properties as props and anything it watches in namespace.
func planeTrigger(t v1beta1.ClusterPlaneTrigger, namespace string, props *runtime.RawExtension, action engine.Action) (engine.Trigger, error) {
	source, err := engine.ParseSource(string(t.Source.Type), props)
	if err != nil {
		return engine.Trigger{}, err
	}
	out := engine.Trigger{Name: t.Name, Source: source, Filter: t.Filter, Action: action}
	if t.Cooldown != nil {
		out.Cooldown = t.Cooldown.Duration
	}
	if w := source.Resource; w != nil {
		switch {
		case w.Kind == "Secret":
			return out, errors.New("a Secret can't be watched")
		case strings.Contains(w.APIVersion+w.Kind, "$("):
			return out, errors.New("apiVersion and kind can't be read from anywhere: write them out")
		case w.Namespace != "" || len(w.Clusters) > 0:
			return out, errors.New("only the plane's own namespace on the hub can be watched: leave namespace and clusters out")
		}
		w.Namespace, out.Debounce = namespace, quietFor
	}
	return out, engine.Check(out)
}

// Triggers runs the triggers of the planes that clusters and shared infrastructure were sent, and is the only writer of
// status.triggers.
type Triggers struct {
	// Client reads through the cache, and writes as the user in its context.
	Client client.Client
	// Live reads past the cache, for whether the last Operation has finished.
	Live   client.Reader
	engine *engine.Engine
	// off is why none can fire.
	off string

	mu sync.Mutex
	// known are the triggers of each owner, with their firings and without NextFire.
	known map[engine.Owner][]v1beta1.SpokeClusterTrigger
	// changed are the owners whose status is to be written.
	changed map[engine.Owner]bool
}

// NewTriggers has the manager run triggers, or say that they can't fire where off says why.
func NewTriggers(mgr ctrl.Manager, off string) (*Triggers, error) {
	dyn, err := dynamic.NewForConfig(mgr.GetConfig())
	if err != nil {
		return nil, err
	}
	t, err := newTriggers(mgr.GetClient(), mgr.GetAPIReader(), dyn, mgr.GetRESTMapper(), off)
	if err != nil {
		return nil, err
	}
	if err := mgr.Add(t.engine); err != nil {
		return nil, err
	}
	return t, mgr.Add(t)
}

func newTriggers(cli client.Client, live client.Reader, dyn dynamic.Interface, mapper meta.RESTMapper, off string) (*Triggers, error) {
	t := &Triggers{Client: cli, Live: live, off: off, known: map[engine.Owner][]v1beta1.SpokeClusterTrigger{}, changed: map[engine.Owner]bool{}}
	var err error
	t.engine, err = engine.New(engine.Options{
		Clients:  func(context.Context, string) (dynamic.Interface, meta.RESTMapper, error) { return dyn, mapper, nil },
		OnChange: t.touch,
	})
	return t, err
}

func engineOwner(shared bool, key types.NamespacedName) engine.Owner {
	kind := v1beta1.SpokeClusterKind
	if shared {
		kind = v1beta1.SharedInfrastructureKind
	}
	return engine.Owner{Kind: kind, Namespace: key.Namespace, Name: key.Name}
}

// touch has o's status written.
func (t *Triggers) touch(o engine.Owner) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.changed[o] = true
}

// Remove stops the triggers of what key names.
func (t *Triggers) Remove(shared bool, key types.NamespacedName) {
	if t == nil {
		return
	}
	o := engineOwner(shared, key)
	t.engine.Remove(o)
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.known, o)
	delete(t.changed, o)
}

// Sync runs the triggers of the plane revisions that sc was last sent, and no others. shared is sc where it is shared
// infrastructure. Those that run stay as they are where they can't be worked out now.
func (t *Triggers) Sync(ctx context.Context, sc *v1beta1.SpokeCluster, shared *v1beta1.SharedInfrastructure) {
	if t == nil {
		return
	}
	o := engineOwner(shared != nil, client.ObjectKeyFromObject(sc))
	run, known, err := t.workOut(ctx, o, sc, shared)
	if err == nil {
		err = t.engine.Sync(o, run)
	}
	if err != nil {
		klog.ErrorS(err, "Unable to work out the triggers of a cluster", "kind", o.Kind, "namespace", o.Namespace, "name", o.Name)
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	was, seen := t.known[o]
	if !seen {
		// What was written before KubeVela started again.
		was = sc.Status.Triggers
	}
	for i := range known {
		if j := indexOf(was, known[i].Plane, known[i].Name); j >= 0 {
			known[i].History = was[j].History
		}
	}
	t.known[o], t.changed[o] = known, true
}

func indexOf(all []v1beta1.SpokeClusterTrigger, plane, name string) int {
	return slices.IndexFunc(all, func(e v1beta1.SpokeClusterTrigger) bool { return e.Plane == plane && e.Name == name })
}

// engineName is what the engine knows a plane's trigger by. Neither has a slash.
func engineName(plane, trigger string) string { return plane + "/" + trigger }

// workOut returns the triggers of sc that can run, and all it has, which say why where one can't.
func (t *Triggers) workOut(ctx context.Context, o engine.Owner, sc *v1beta1.SpokeCluster, shared *v1beta1.SharedInfrastructure) ([]engine.Trigger, []v1beta1.SpokeClusterTrigger, error) {
	planes, err := t.sent(ctx, sc, shared)
	if err != nil {
		return nil, nil, err
	}
	var run []engine.Trigger
	var known []v1beta1.SpokeClusterTrigger
	for _, p := range planes {
		if len(p.spec.Triggers) == 0 {
			continue
		}
		vars, at, err := triggerVars(sc, p.spec, p.in)
		for _, spec := range p.spec.Triggers {
			entry := v1beta1.SpokeClusterTrigger{Plane: p.in.Name, Name: spec.Name, Template: spec.Operation.Template, Message: t.off}
			var ready engine.Trigger
			if err == nil && t.off == "" {
				var problem error
				if ready, problem = t.ready(o, sc, p.in.Name, at, spec, vars); problem == nil {
					run = append(run, ready)
					describe(&entry, ready.Source)
				} else {
					entry.Message = problem.Error()
				}
			} else if err != nil {
				entry.Message = err.Error()
			}
			known = append(known, entry)
		}
	}
	return run, known, nil
}

// sentPlane is a plane that a cluster was sent.
type sentPlane struct {
	in   v1beta1.ClusterBlueprintPlane
	spec v1beta1.ClusterPlaneSpec
}

// sent are the planes that sc was last sent. What can't be worked out is in its health, and it keeps the triggers it has.
func (t *Triggers) sent(ctx context.Context, sc *v1beta1.SpokeCluster, shared *v1beta1.SharedInfrastructure) ([]sentPlane, error) {
	if shared != nil {
		if planeStatus(sc.Status.Planes, v1beta1.SharedInfrastructurePlane).Run == nil {
			return nil, nil
		}
		return []sentPlane{{v1beta1.ClusterBlueprintPlane{Name: v1beta1.SharedInfrastructurePlane}, shared.Spec.Plane.Plane()}}, SharedPlaneProblem(shared)
	}
	if sc.Status.DispatchedRevision == "" {
		return nil, nil
	}
	bp := &v1beta1.ClusterBlueprintRevision{}
	if err := t.Client.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: sc.Status.DispatchedRevision}, bp); err != nil {
		return nil, err
	}
	planes, err := clusterplane.Valued(sc, bp.Spec.Blueprint.Planes, sc.Status.Shared)
	if err != nil {
		return nil, err
	}
	var out []sentPlane
	for _, p := range planes {
		at := planeStatus(sc.Status.Planes, p.Name).Revision
		if at == "" {
			continue
		}
		rev := &v1beta1.ClusterPlaneRevision{}
		if err := t.Client.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: at}, rev); err != nil {
			return nil, err
		}
		out = append(out, sentPlane{p, rev.Spec.Plane})
	}
	return out, nil
}

// describe has entry say what fires it.
func describe(entry *v1beta1.SpokeClusterTrigger, source engine.Source) {
	if s := source.Schedule; s != nil {
		entry.Schedule, entry.TimeZone = s.Schedule, s.TimeZone
	}
	if w := source.Resource; w != nil {
		entry.Watches = strings.TrimSpace(w.Kind + " " + w.Name)
	}
}

// triggerVars is what the triggers of a plane read for sc, and the cluster they start Operations on.
func triggerVars(sc *v1beta1.SpokeCluster, spec v1beta1.ClusterPlaneSpec, p v1beta1.ClusterBlueprintPlane) (map[string]any, string, error) {
	var values []byte
	if p.Properties != nil {
		values = p.Properties.Raw
	}
	params, err := tenancy.PlaneParameter(spec.Parameter, values)
	if err != nil {
		return nil, "", err
	}
	reads := map[string]any{}
	for _, d := range p.DependsOn {
		reads[d] = asAny(planeStatus(sc.Status.Planes, d).Outputs)
	}
	vars, at := readable(sc, spec.StageOf(), params, reads, others{requires: clusterrequires.Values(sc.Status.Requirements), shared: clusterrequires.SharedValues(sc.Status.Shared)})
	return vars, at, nil
}

// ready is spec, a trigger of a plane of o, with what it reads looked up.
func (t *Triggers) ready(o engine.Owner, sc *v1beta1.SpokeCluster, plane, at string, spec v1beta1.ClusterPlaneTrigger, vars map[string]any) (engine.Trigger, error) {
	props, err := tenancy.ResolvePlane(spec.Source.Properties, vars)
	if err != nil {
		return engine.Trigger{}, err
	}
	op := spec.Operation
	if op.Parameters != nil {
		if op.Parameters, err = tenancy.ResolvePlane(op.Parameters, vars); err != nil {
			return engine.Trigger{}, err
		}
	}
	out, err := planeTrigger(spec, o.Namespace, props, engine.ActionFunc(func(ctx context.Context, ev engine.Event) error {
		return t.fire(ctx, o, plane, spec.Name, at, op, ev)
	}))
	if err != nil {
		return out, err
	}
	out.Name = engineName(plane, spec.Name)
	if i := indexOf(sc.Status.Triggers, plane, spec.Name); i >= 0 && len(sc.Status.Triggers[i].History) > 0 {
		// It cools down from there, also where KubeVela has started again since.
		out.Recorded = &engine.TriggerStatus{LastFired: &sc.Status.Triggers[i].History[0].Time.Time}
	}
	return out, nil
}

// fire starts the Operation of a trigger, and records what came of it.
func (t *Triggers) fire(ctx context.Context, o engine.Owner, plane, trigger, at string, spec v1beta1.ClusterPlaneTriggerOperation, ev engine.Event) error {
	f := v1beta1.SpokeClusterTriggerFiring{Time: metav1.Now()}
	var err error
	f.Operation, f.Result, err = t.start(ctx, o, plane, trigger, at, spec, ev)
	if err != nil {
		f.Message = err.Error()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if i := indexOf(t.known[o], plane, trigger); i >= 0 {
		all := t.known[o]
		all[i].History = append([]v1beta1.SpokeClusterTriggerFiring{f}, all[i].History[:min(len(all[i].History), triggerHistory-1)]...)
		t.changed[o] = true
	}
	return err
}

// start creates the Operation as the trigger's ServiceAccount, for admission to hold it to what that may do.
func (t *Triggers) start(ctx context.Context, o engine.Owner, plane, trigger, at string, spec v1beta1.ClusterPlaneTriggerOperation, ev engine.Event) (string, v1beta1.SpokeTriggerResult, error) {
	sc, err := t.owner(ctx, o)
	if err != nil {
		return "", v1beta1.SpokeTriggerFailed, err
	}
	if at != multicluster.ClusterLocalName && !connected(sc) {
		return "", v1beta1.SpokeTriggerFailed, errors.New("the cluster is not connected")
	}
	labels := map[string]string{LabelTriggerCluster: o.Name, LabelPlane: plane, LabelTrigger: trigger}
	if clusterrequires.IsShared(sc) {
		delete(labels, LabelTriggerCluster)
		labels[LabelTriggerInfrastructure] = o.Name
	}
	var before v2alpha1.OperationList
	if err := t.Live.List(ctx, &before, client.InNamespace(o.Namespace), client.MatchingLabels(labels)); err != nil {
		return "", v1beta1.SpokeTriggerFailed, err
	}
	name := operationName(sc, plane, trigger, ev)
	for i := range before.Items {
		switch op := &before.Items[i]; {
		case op.Name == name:
			// Another KubeVela started it for this same event, before this one took over.
			return name, v1beta1.SpokeTriggerStarted, nil
		case !op.IsTerminal():
			return op.Name, v1beta1.SpokeTriggerSkipped, fmt.Errorf("the Operation %s has not finished", op.Name)
		}
	}
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: o.Namespace, Name: name, Labels: labels},
		Spec: v2alpha1.OperationSpec{Template: spec.Template, Clusters: []string{at}, Parameters: spec.Parameters}}
	as := request.WithUser(ctx, &user.DefaultInfo{Name: serviceaccount.MakeUsername(o.Namespace, spec.ServiceAccountName)})
	if err := t.Client.Create(as, op); err != nil {
		return "", v1beta1.SpokeTriggerFailed, err
	}
	return name, v1beta1.SpokeTriggerStarted, nil
}

// operationName is the same each time for one event, so that it starts one Operation whoever handles it.
func operationName(sc *v1beta1.SpokeCluster, plane, trigger string, ev engine.Event) string {
	h := fnv.New64a()
	fmt.Fprintf(h, "%s/%s/%s/%s", sc.UID, plane, trigger, eventKey(ev))
	// A SpokeCluster's name may have dots, which some of what an Operation makes can't.
	base := strings.ReplaceAll(sc.Name, ".", "-") + "-" + trigger
	hash := rand.SafeEncodeString(fmt.Sprintf("%x", h.Sum64()))
	hash = hash[:min(len(hash), 10)]
	return strings.TrimRight(base[:min(len(base), longestName-1-len(hash))], "-") + "-" + hash
}

// eventKey tells one event from another: the minute of a schedule, or the version of an object.
func eventKey(ev engine.Event) string {
	switch data := ev.Context["data"].(type) {
	case engine.CronEvent:
		return data.TimeFired.UTC().Truncate(time.Minute).Format(time.RFC3339)
	case map[string]any:
		m, _ := data["metadata"].(map[string]any)
		return fmt.Sprint(m["uid"], "/", m["resourceVersion"], "/", ev.Context["event"])
	}
	return fmt.Sprint(ev.Context["timestamp"])
}

// owner reads what o is.
func (t *Triggers) owner(ctx context.Context, o engine.Owner) (*v1beta1.SpokeCluster, error) {
	r := &Reconciler{Client: t.Client, Shared: o.Kind == v1beta1.SharedInfrastructureKind}
	sc, _, err := r.get(ctx, client.ObjectKey{Namespace: o.Namespace, Name: o.Name})
	return sc, err
}

// NeedLeaderElection has one KubeVela write, the one whose engine runs.
func (t *Triggers) NeedLeaderElection() bool { return true }

// Start writes status.triggers where it changed, until ctx ends.
func (t *Triggers) Start(ctx context.Context) error {
	tick := time.NewTicker(writeEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			t.flush(ctx)
		}
	}
}

func (t *Triggers) flush(ctx context.Context) {
	t.mu.Lock()
	changed := t.changed
	t.changed = map[engine.Owner]bool{}
	t.mu.Unlock()
	for o := range changed {
		if err := t.writeStatus(ctx, o); err != nil {
			klog.ErrorS(err, "Unable to write status.triggers", "kind", o.Kind, "namespace", o.Namespace, "name", o.Name)
			t.touch(o)
		}
	}
}

func (t *Triggers) writeStatus(ctx context.Context, o engine.Owner) error {
	t.mu.Lock()
	known, ok := t.known[o]
	next := make([]v1beta1.SpokeClusterTrigger, len(known))
	for i := range known {
		next[i] = *known[i].DeepCopy()
	}
	t.mu.Unlock()
	if !ok {
		return nil
	}
	for _, at := range t.engine.Status(o) {
		plane, name, _ := strings.Cut(at.Name, "/")
		i := indexOf(next, plane, name)
		if i < 0 {
			continue
		}
		if next[i].Message = at.Waiting; at.NextFire != nil {
			next[i].NextFire = &metav1.Time{Time: at.NextFire.Truncate(time.Second)}
		}
	}
	sc, err := t.owner(ctx, o)
	if err != nil {
		return client.IgnoreNotFound(err)
	}
	if equality.Semantic.DeepEqual(sc.Status.Triggers, next) || len(sc.Status.Triggers)+len(next) == 0 {
		return nil
	}
	was := sc.DeepCopy()
	sc.Status.Triggers = next
	return client.IgnoreNotFound(clusterrequires.PatchStatus(ctx, t.Client, sc, was, false))
}
