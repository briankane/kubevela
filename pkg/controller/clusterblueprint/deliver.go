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
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	velaevent "github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/kubevela/pkg/controller/sharding"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/client-go/util/jsonpath"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// What a plane is deployed to a cluster as says which plane and revision it is of. What it is for, a cluster or shared
// infrastructure, is LabelTriggerCluster or LabelTriggerInfrastructure.
const (
	LabelPlane         = "cluster.oam.dev/plane"
	LabelPlaneRevision = "cluster.oam.dev/plane-revision"
)

const (
	// resync is how often a cluster is looked at again with nothing having changed on the hub.
	resync = 5 * time.Minute
	// outputLimit bounds one output, since every one is kept in status.
	outputLimit = 1024
)

// Delivery is a plane worked out for one cluster.
type Delivery struct {
	// Plane is its name in the blueprint, Revision its ClusterPlaneRevision.
	Plane, Revision string
	// Cluster is where the plane goes: the hub for one that makes the cluster, or that is shared.
	Cluster string
	// Namespace is where what names none goes.
	Namespace string
	Spec      v1beta1.ApplicationSpec
	Outputs   []v1beta1.ClusterPlaneOutput
	// Sensitive are the components that may hold what a source marks sensitive.
	Sensitive map[string]bool
	// Expressions has the expressions left in Spec worked out as it is deployed.
	Expressions bool
}

// Delivered is how a plane is on a cluster.
type Delivered struct {
	Phase v1beta1.SpokePlanePhase
	// Message says what it waits for.
	Message    string
	Components []v1beta1.SpokeClusterPlaneComponent
	Sources    []v1beta1.SpokeClusterPlaneSource
	// Outputs are read once it is healthy.
	Outputs map[string]string
}

// Deliverer gets planes onto a cluster and keeps them there.
type Deliverer interface {
	// Open starts one pass over a cluster.
	Open(ctx context.Context, sc *v1beta1.SpokeCluster) (Pass, error)
	// Forget stops keeping what a cluster was given, and leaves it all there.
	Forget(ctx context.Context, sc *v1beta1.SpokeCluster) error
}

// Pass is one pass over a cluster. Planes are delivered in the order they depend on each other.
type Pass interface {
	// Deliver brings a plane to d.
	Deliver(ctx context.Context, d Delivery) (Delivered, error)
	// Planes are those with anything on the cluster, the last delivered last.
	Planes() []string
	// Remove takes a plane off the cluster, and reports whether it has all gone.
	Remove(ctx context.Context, plane string) (bool, error)
	// Keep has a plane that nothing new is to be delivered of stay as it was delivered last, and says how it is, but
	// for its outputs. Where there is no record of it, nothing is said.
	Keep(ctx context.Context, plane string) (Delivered, error)
	// Forget stops keeping a plane, and leaves what it made there.
	Forget(ctx context.Context, plane string) error
	// Next is how soon any plane is to be looked at again, or 0 where none said.
	Next() time.Duration
}

// Deployer deploys each plane to its cluster as the Application controller deploys an Application, without there being one:
// how far it has got is in the cluster's status, and the cluster controls the records kept for it.
type Deployer struct {
	Client client.Client
	// Reader reads the hub past the cache. Nil reads with Client.
	Reader client.Reader
	Engine *application.Reconciler
	// Recorder is where the warnings of the planes go, on their cluster.
	Recorder velaevent.Recorder
	// Admit refuses what an Application would be refused for. was is what is deployed now, or nil. Nil refuses nothing.
	Admit Admit
	// looked is when each plane is to be looked at again where nothing about it changes before that.
	looked sync.Map
	// Settle is how long an Application that a plane is to be deployed without is left before it goes. Zero is settleTime.
	Settle time.Duration
	// takenOver are the clusters that have no such Applications.
	takenOver sync.Map
}

type lookKey struct {
	cluster types.UID
	plane   string
}

type look struct {
	version string
	next    time.Time
}

type planesPass struct {
	*Deployer
	sc *v1beta1.SpokeCluster
	// waits is why nothing is to be done with a plane yet.
	waits map[string]string
	// next is the first time that any of them is to be looked at again.
	next time.Time
}

func (a *Deployer) live() client.Reader {
	if a.Reader != nil {
		return a.Reader
	}
	return a.Client
}

func (a *Deployer) run(sc *v1beta1.SpokeCluster, plane string) *clusterplane.Run {
	return clusterplane.NewRun(a.Client, a.Reader, sc, plane)
}

// labelsFor are what the Application that a plane on sc is deployed as has.
func labelsFor(sc *v1beta1.SpokeCluster) client.MatchingLabels {
	key := LabelTriggerCluster
	if clusterrequires.IsShared(sc) {
		key = LabelTriggerInfrastructure
	}
	return client.MatchingLabels{key: labelValue(sc.Name)}
}

// labelValue is name as a label can hold it.
func labelValue(name string) string { return shortened(name) }

// shortened is name within longestName, a long one cut and given a hash of the whole.
func shortened(name string) string {
	if len(name) <= longestName {
		return name
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	hash := rand.SafeEncodeString(fmt.Sprint(h.Sum32()))
	return strings.TrimRight(name[:longestName-len(hash)-1], ".-") + "-" + hash
}

// Open implements Deliverer.
func (a *Deployer) Open(ctx context.Context, sc *v1beta1.SpokeCluster) (Pass, error) {
	waits, err := a.takeOver(ctx, sc)
	if err != nil {
		return nil, err
	}
	p := &planesPass{Deployer: a, sc: sc, waits: waits}
	if len(waits) > 0 {
		p.by(time.Now().Add(a.settle()))
	}
	return p, nil
}

// Forget implements Deliverer. Nothing is asked of the cluster, which may be out of reach.
func (a *Deployer) Forget(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	if err := a.leave(ctx, sc); err != nil {
		return err
	}
	for _, plane := range slices.Clone(sc.Status.Planes) {
		if err := a.forget(ctx, sc, plane); err != nil {
			return err
		}
	}
	return nil
}

func (a *Deployer) forget(ctx context.Context, sc *v1beta1.SpokeCluster, plane v1beta1.SpokeClusterPlane) error {
	if plane.Run == nil {
		return nil
	}
	name := plane.Run.Name
	trackers, err := a.trackers(ctx, name, sc.Namespace, sc.UID)
	if err != nil {
		return err
	}
	for i := range trackers {
		if err := a.drop(ctx, &trackers[i]); err != nil {
			return err
		}
	}
	if err := a.tidy(ctx, sc, name); err != nil {
		return err
	}
	if err := a.run(sc, plane.Name).Put(ctx, nil); err != nil {
		return client.IgnoreNotFound(err)
	}
	a.looked.Delete(lookKey{sc.UID, plane.Name})
	return nil
}

// drop deletes o with nothing done for its finalizers.
func (a *Deployer) drop(ctx context.Context, o client.Object) error {
	if len(o.GetFinalizers()) > 0 {
		was := o.DeepCopyObject().(client.Object)
		o.SetFinalizers(nil)
		if err := a.Client.Patch(ctx, o, client.MergeFrom(was)); err != nil {
			return client.IgnoreNotFound(err)
		}
	}
	return client.IgnoreNotFound(a.Client.Delete(ctx, o))
}

// trackers are those of the Application of that name whose UID is of.
func (a *Deployer) trackers(ctx context.Context, name, namespace string, of types.UID) ([]v1beta1.ResourceTracker, error) {
	var list v1beta1.ResourceTrackerList
	err := a.live().List(ctx, &list, client.MatchingLabels{oam.LabelAppName: name, oam.LabelAppNamespace: namespace})
	return slices.DeleteFunc(list.Items, func(rt v1beta1.ResourceTracker) bool {
		uid := rt.Labels[oam.LabelAppUID]
		return uid != "" && uid != string(of)
	}), err
}

// tidy deletes the records of a plane that sc controls. Deleting an Application would have them collected.
func (a *Deployer) tidy(ctx context.Context, sc *v1beta1.SpokeCluster, name string) error {
	of := []client.ListOption{client.InNamespace(sc.Namespace), client.MatchingLabels{oam.LabelAppName: name}}
	var revisions v1beta1.ApplicationRevisionList
	if err := a.live().List(ctx, &revisions, of...); err != nil {
		return err
	}
	// A workflow's context has no labels.
	var contexts corev1.ConfigMapList
	if err := a.live().List(ctx, &contexts, client.InNamespace(sc.Namespace)); err != nil {
		return err
	}
	var secrets corev1.SecretList
	if err := a.live().List(ctx, &secrets, of...); err != nil {
		return err
	}
	var all []client.Object
	for i := range revisions.Items {
		all = append(all, &revisions.Items[i])
	}
	for i := range contexts.Items {
		if o := &contexts.Items[i]; o.Labels[oam.LabelAppName] == name || strings.HasPrefix(o.Name, "workflow-"+name+"-context") {
			all = append(all, o)
		}
	}
	for i := range secrets.Items {
		all = append(all, &secrets.Items[i])
	}
	for _, o := range all {
		if !metav1.IsControlledBy(o, sc) {
			continue
		}
		if err := client.IgnoreNotFound(a.Client.Delete(ctx, o)); err != nil {
			return err
		}
	}
	return nil
}

// Forget implements Pass.
func (p *planesPass) Forget(ctx context.Context, plane string) error {
	return p.forget(ctx, p.sc, planeStatus(p.sc.Status.Planes, plane))
}

// Planes implements Pass.
func (p *planesPass) Planes() []string {
	there := slices.DeleteFunc(slices.Clone(p.sc.Status.Planes), func(s v1beta1.SpokeClusterPlane) bool { return s.Run == nil })
	slices.SortStableFunc(there, func(a, b v1beta1.SpokeClusterPlane) int { return cmp.Compare(a.Run.Order, b.Run.Order) })
	var out []string
	for _, s := range there {
		out = append(out, s.Name)
	}
	for _, plane := range slices.Sorted(maps.Keys(p.waits)) {
		if !slices.Contains(out, plane) {
			out = append(out, plane)
		}
	}
	return out
}

// Next implements Pass.
func (p *planesPass) Next() time.Duration {
	if p.next.IsZero() {
		return 0
	}
	return max(time.Until(p.next), time.Second)
}

// Remove implements Pass.
func (p *planesPass) Remove(ctx context.Context, plane string) (bool, error) {
	if p.waits[plane] != "" {
		return false, nil
	}
	run := p.run(p.sc, plane).Leaving()
	state := run.State()
	if state == nil {
		return true, nil
	}
	name := state.Name
	if err := p.look(ctx, plane, run, true); err != nil {
		return false, err
	}
	if run.State() != nil {
		return false, nil
	}
	return true, p.tidy(ctx, p.sc, name)
}

// Keep implements Pass.
func (p *planesPass) Keep(ctx context.Context, plane string) (Delivered, error) {
	run := p.run(p.sc, plane)
	if run.State() == nil || p.waits[plane] != "" {
		return Delivered{}, nil
	}
	app, err := run.Application(ctx)
	if errors.Is(err, clusterplane.ErrNotRecorded) {
		return Delivered{}, nil
	}
	if err != nil {
		return Delivered{}, err
	}
	run = run.As(app)
	if err := p.look(ctx, plane, run, false); err != nil {
		return Delivered{}, err
	}
	if app, err = run.Application(ctx); err != nil {
		return Delivered{}, err
	}
	return state(app, Delivery{Spec: app.Spec}), nil
}

// Deliver implements Pass.
func (p *planesPass) Deliver(ctx context.Context, d Delivery) (Delivered, error) {
	if why := p.waits[d.Plane]; why != "" {
		return Delivered{Phase: v1beta1.SpokePlaneProgressing, Message: why}, nil
	}
	if err := p.namespace(ctx, d.Cluster, d.Namespace); err != nil {
		return Delivered{}, err
	}
	want, err := p.wanted(d)
	if err != nil {
		return Delivered{}, err
	}
	run := p.run(p.sc, d.Plane)
	version, same := versionAfter(run.State(), want.Annotations[oam.AnnotationPublishVersion])
	want.Annotations[oam.AnnotationPublishVersion] = version
	if !same {
		if err := p.begin(ctx, run, d.Plane, want); err != nil {
			return Delivered{}, err
		}
	}
	run = run.As(want)
	if err := p.look(ctx, d.Plane, run, false); err != nil {
		return Delivered{}, err
	}
	app, err := run.Application(ctx)
	if err != nil {
		return Delivered{}, err
	}
	out := state(app, d)
	if out.Phase != v1beta1.SpokePlaneHealthy {
		return out, nil
	}
	if out.Outputs, err = p.outputs(ctx, app, d); err != nil {
		out.Phase, out.Message = v1beta1.SpokePlaneProgressing, err.Error()
	}
	return out, nil
}

// versionAfter is the version of what hashes to content, and whether the run is of that already. The engine refuses a version
// older than another it still has records of, so what a plane goes back to has a new one.
func versionAfter(run *v1beta1.SpokeClusterPlaneRun, content string) (string, bool) {
	if run == nil {
		return content, false
	}
	if of, _, _ := strings.Cut(run.Version, "-"); of == content {
		return run.Version, true
	}
	return fmt.Sprintf("%s-%d", content, run.Generation+1), false
}

// look has the engine carry on with a run, unless it was to be left until later and nothing about it has changed. One that is
// leaving is never left: it goes on once its trackers are gone, which its state does not say. Why it could not is in the
// run's status, and what is returned is that it could not be written there.
func (p *planesPass) look(ctx context.Context, plane string, run *clusterplane.Run, leaving bool) error {
	key := lookKey{p.sc.UID, plane}
	before := run.State()
	version := clusterplane.Version(before)
	if last, ok := p.looked.Load(key); ok && !leaving {
		if last := last.(look); last.version == version && time.Now().Before(last.next) {
			p.by(last.next)
			return nil
		}
	}
	at := reconcile.Request{NamespacedName: client.ObjectKey{Namespace: p.sc.Namespace, Name: before.Name}}
	res, err := p.Engine.Through(run, planeEvents{to: p.Recorder, of: self(p.sc), plane: plane}).Reconcile(oam.WithRecordOwner(ctx, run.Owner()), at)
	if apierrors.IsConflict(err) {
		return err
	}
	after := run.State()
	next := time.Now().Add(res.RequeueAfter)
	if err != nil {
		klog.ErrorS(err, "Cannot carry on with a plane", "cluster", klog.KObj(p.sc), "plane", plane)
		if after != nil && clusterplane.Version(after) == version && !saysWhy(after) {
			return err
		}
		next = time.Now().Add(retry)
	}
	if leaving {
		p.looked.Delete(key)
	} else {
		p.looked.Store(key, look{version: clusterplane.Version(after), next: next})
	}
	p.by(next)
	return nil
}

func (p *planesPass) by(at time.Time) {
	if p.next.IsZero() || at.Before(p.next) {
		p.next = at
	}
}

// saysWhy is whether a run's status says that something went wrong.
func saysWhy(run *v1beta1.SpokeClusterPlaneRun) bool {
	return slices.ContainsFunc(run.Status.Conditions, func(c condition.Condition) bool {
		return c.Status == corev1.ConditionFalse && c.Message != ""
	})
}

// planeEvents has the warnings of a plane be of its cluster.
type planeEvents struct {
	to    velaevent.Recorder
	of    runtime.Object
	plane string
}

// Event implements event.Recorder.
func (e planeEvents) Event(_ runtime.Object, said velaevent.Event) {
	if e.to == nil || said.Type != velaevent.TypeWarning {
		return
	}
	said.Message = "plane " + e.plane + ": " + said.Message
	e.to.Event(e.of, said)
}

// WithAnnotations implements event.Recorder.
func (e planeEvents) WithAnnotations(keysAndValues ...string) velaevent.Recorder {
	if e.to != nil {
		e.to = e.to.WithAnnotations(keysAndValues...)
	}
	return e
}

// sharedPolicy has what more than one SharedInfrastructure makes belong to them all, as long as they want the same of it.
var sharedPolicy = v1beta1.AppPolicy{Name: "vela-shared", Type: v1alpha1.SharedResourcePolicyType,
	Properties: &runtime.RawExtension{Raw: []byte(`{"rules":[{"selector":{"oamTypes":["WORKLOAD","TRAIT"]},"requireSame":true}]}`)}}

// wanted is the Application of d, all but its name.
func (p *planesPass) wanted(d Delivery) (*v1beta1.Application, error) {
	spec, err := clusterplane.Place(d.Spec, d.Namespace, d.Cluster)
	if err != nil {
		return nil, err
	}
	if clusterrequires.IsShared(p.sc) {
		spec.Policies = append(spec.Policies, sharedPolicy)
	}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: p.sc.Namespace, Labels: labelsFor(p.sc)}, Spec: spec}
	app.Labels[LabelPlane], app.Labels[LabelPlaneRevision] = d.Plane, labelValue(d.Revision)
	app.Annotations = map[string]string{
		oam.AnnotationPublishVersion:            "p" + tenancy.SpecHash([]any{d.Revision, d.Namespace, spec}),
		oam.AnnotationPlacementNamespaceDefault: "true",
	}
	if d.Expressions {
		app.Annotations[oam.AnnotationCelExpressions] = "true"
	}
	oamutil.NameWorkflowSteps(app)
	if sharding.EnableSharding {
		// The caches hold only what says it is this shard's.
		sharding.SetScheduledShardID(app, sharding.ShardID)
	}
	return app, nil
}

// begin has the run of a plane be the first, or the next, of want.
func (p *planesPass) begin(ctx context.Context, run *clusterplane.Run, plane string, want *v1beta1.Application) error {
	var name string
	if state := run.State(); state != nil {
		name = state.Name
	} else {
		var err error
		if name, err = p.name(ctx, plane); err != nil {
			return err
		}
	}
	if p.Admit != nil {
		next := want.DeepCopy()
		next.Name, next.UID = name, p.sc.UID
		was, err := run.Application(ctx)
		if err != nil && !errors.Is(err, clusterplane.ErrNotRecorded) && !apierrors.IsNotFound(err) {
			return err
		}
		if err := p.Admit(ctx, next, was); err != nil {
			return err
		}
	}
	return run.Begin(ctx, name, want.Annotations[oam.AnnotationPublishVersion])
}

// name is what a plane goes by: the cluster's name and its own, with a hash where an Application or another plane has that.
func (p *planesPass) name(ctx context.Context, plane string) (string, error) {
	name := p.sc.Name + "-" + plane
	for _, name := range []string{shortened(name), shortened(name + "-" + tenancy.SpecHash([]string{p.sc.Name, plane})[:6])} {
		key := client.ObjectKey{Namespace: p.sc.Namespace, Name: name}
		switch err := p.live().Get(ctx, key, &v1beta1.Application{}); {
		case err == nil:
			continue
		case !apierrors.IsNotFound(err):
			return "", err
		}
		taken, err := clusterplane.HasRun(ctx, p.live(), key)
		if err != nil {
			return "", err
		}
		if !taken {
			return name, nil
		}
	}
	return "", fmt.Errorf("the name %s is in use by an Application", name)
}

// namespace makes the one a plane's objects go in by default. It is nobody's, and stays.
func (p *planesPass) namespace(ctx context.Context, cluster, name string) error {
	ctx = multicluster.ContextWithClusterName(ctx, cluster)
	err := p.Client.Get(ctx, client.ObjectKey{Name: name}, &corev1.Namespace{})
	if !apierrors.IsNotFound(err) {
		return err
	}
	err = p.Client.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
	if apierrors.IsAlreadyExists(err) {
		return nil
	}
	return err
}

// state is how a plane is, going by the Application it is deployed as.
func state(app *v1beta1.Application, d Delivery) Delivered {
	st := app.Status
	out := Delivered{Phase: v1beta1.SpokePlaneProgressing}
	ran := st.Workflow != nil && st.Workflow.AppRevision == app.Annotations[oam.AnnotationPublishVersion]
	for _, s := range d.Spec.Sources {
		at := sourceState(st.Sources, s.Name)
		if ran && !ptr.Deref(s.AutoUpdate, false) && !st.Workflow.StartTime.IsZero() {
			// It is read as the workflow runs, and kept until it runs again.
			at.ReadAt = st.Workflow.StartTime.DeepCopy()
		}
		out.Sources = append(out.Sources, at)
	}
	slices.SortFunc(out.Sources, func(a, b v1beta1.SpokeClusterPlaneSource) int { return strings.Compare(a.Name, b.Name) })
	settled := ran && (st.Phase == common.ApplicationRunning || st.Phase == common.ApplicationUnhealthy)
	for _, c := range d.Spec.Components {
		s := v1beta1.SpokeClusterPlaneComponent{Name: c.Name, Phase: v1beta1.SpokePlaneWaiting}
		if i := slices.IndexFunc(st.Services, func(x common.ApplicationComponentStatus) bool { return x.Name == c.Name }); ran && i >= 0 {
			at := st.Services[i]
			s.Phase, s.Message = v1beta1.SpokePlaneProgressing, at.Message
			switch {
			case at.Healthy:
				s.Phase = v1beta1.SpokePlaneHealthy
			case settled:
				s.Phase = v1beta1.SpokePlaneDegraded
			}
			for _, t := range at.Traits {
				if !t.Healthy && at.Message == "" {
					s.Message = strings.TrimSuffix("trait "+atRevision.ReplaceAllString(t.Type, "")+": "+t.Message, ": ")
				}
			}
		}
		out.Components = append(out.Components, s)
		if s.Phase != v1beta1.SpokePlaneHealthy && s.Phase != v1beta1.SpokePlaneWaiting && out.Message == "" {
			out.Message = strings.TrimSuffix("component "+s.Name+": "+s.Message, ": ")
		}
	}
	if !ran {
		// It has not got as far as its workflow. The conditions of an older spec say nothing of this one.
		for _, c := range st.Conditions {
			if st.ObservedGeneration == app.Generation && c.Status == corev1.ConditionFalse && c.Type != condition.TypeReady && c.Message != "" {
				out.Phase, out.Message = v1beta1.SpokePlaneFailed, plainly(c.Message)
			}
		}
		return out
	}
	switch st.Phase {
	case common.ApplicationRunning:
		out.Phase, out.Message = v1beta1.SpokePlaneHealthy, ""
	case common.ApplicationUnhealthy:
		out.Phase = v1beta1.SpokePlaneDegraded
	case common.ApplicationWorkflowSuspending:
		out.Message = suspended(st.Workflow)
	case common.ApplicationWorkflowFailed, common.ApplicationWorkflowTerminated:
		_, said := unfinished(st.Workflow)
		out.Phase, out.Message = v1beta1.SpokePlaneFailed, cmp.Or(said, st.Workflow.Message, "its workflow was stopped")
	default:
		failed, said := unfinished(st.Workflow)
		if failed {
			// It is tried again until the workflow gives up on it.
			out.Phase, out.Message = v1beta1.SpokePlaneFailed, said
			break
		}
		out.Message = cmp.Or(out.Message, said, st.Workflow.Message)
	}
	return out
}

// suspended says which step waits for somebody.
func suspended(wf *common.WorkflowStatus) string {
	for _, s := range wf.Steps {
		for _, at := range append([]workflowv1alpha1.StepStatus{s.StepStatus}, s.SubStepsStatus...) {
			if at.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
				return strings.TrimSuffix("suspended at step "+at.Name+": "+at.Message, ": ")
			}
		}
	}
	return "its workflow is suspended"
}

// unfinished is what the first step that failed says, or else the first that has not ended, and whether it failed.
func unfinished(wf *common.WorkflowStatus) (bool, string) {
	running := ""
	for _, s := range wf.Steps {
		said := strings.TrimSuffix("step "+s.Name+": "+plainly(s.Message), ": ")
		switch s.Phase {
		case workflowv1alpha1.WorkflowStepPhaseFailed:
			if s.Reason == wfTypes.StatusReasonTerminate {
				return true, "its workflow was terminated at step " + s.Name
			}
			return true, said
		case workflowv1alpha1.WorkflowStepPhaseRunning, workflowv1alpha1.WorkflowStepPhasePending:
			if s.Message != "" {
				running = cmp.Or(running, said)
			}
		default:
		}
	}
	return false, running
}

// innards are the parts of an Application's messages that name KubeVela's own functions.
var innards = regexp.MustCompile(`function call error(?: for \S+)?: |GenerateComponentManifest: |evaluate (?:base|trait) template (?:trait=\S+ )?app=\S+(?: in namespace=\S+)?: |Dispatch: |pre-dispatch dryrun failed: |Found \d+ errors\. |cannot apply ApplyOption: `)

// atRevision is what an Application's status adds to the name of a definition pinned to a version or a revision.
var atRevision = regexp.MustCompile(`-v\d+(\.\d+)*(-[0-9A-Za-z.-]+)?$`)

// plainly is message without them.
func plainly(message string) string {
	said := innards.ReplaceAllString(message, "")
	if inner, ok := strings.CutPrefix(said, "[("); ok && strings.HasSuffix(inner, ")]") && !strings.Contains(inner, "(") {
		return strings.TrimSuffix(inner, ")]")
	}
	return said
}

// outputs reads a healthy plane's outputs from the cluster.
func (p *planesPass) outputs(ctx context.Context, app *v1beta1.Application, d Delivery) (map[string]string, error) {
	out := map[string]string{}
	if len(d.Outputs) == 0 {
		return out, nil
	}
	trackers, err := p.trackers(ctx, app.Name, p.sc.Namespace, p.sc.UID)
	if err != nil {
		return nil, err
	}
	for _, o := range d.Outputs {
		rec := made(trackers, o.ValueFrom.Component, o.ValueFrom.Kind)
		if rec == nil {
			return nil, fmt.Errorf("output %s: component %s makes no %s", o.Name, o.ValueFrom.Component, cmp.Or(o.ValueFrom.Kind, "object"))
		}
		if gvk := rec.GroupVersionKind(); gvk.Group == "" && gvk.Kind == "Secret" {
			return nil, fmt.Errorf("output %s: an output can't come from a Secret, because it is stored in status", o.Name)
		}
		if d.Sensitive[o.ValueFrom.Component] {
			// What the cluster filled in is not what the plane set.
			if _, err := readPath(rec.Object, o.ValueFrom.FieldPath); err == nil || len(rec.Object) <= 3 {
				return nil, fmt.Errorf("output %s: %w", o.Name, errSensitiveOutput)
			}
		}
		live := &unstructured.Unstructured{}
		live.SetGroupVersionKind(rec.GroupVersionKind())
		if err := p.Client.Get(multicluster.ContextWithClusterName(ctx, d.Cluster), client.ObjectKeyFromObject(rec), live); err != nil {
			return nil, fmt.Errorf("output %s: %w", o.Name, err)
		}
		if out[o.Name], err = readPath(live.Object, o.ValueFrom.FieldPath); err != nil {
			return nil, fmt.Errorf("output %s: %w", o.Name, err)
		}
	}
	return out, nil
}

var errSensitiveOutput = errors.New("it would show a sensitive value")

// made is the first object of a component, of kind if that is given, as it was last applied.
func made(trackers []v1beta1.ResourceTracker, component, kind string) *unstructured.Unstructured {
	newest := slices.SortedFunc(slices.Values(trackers), func(a, b v1beta1.ResourceTracker) int {
		return cmp.Compare(b.Spec.ApplicationGeneration, a.Spec.ApplicationGeneration)
	})
	for _, rt := range newest {
		for _, mr := range rt.Spec.ManagedResources {
			if mr.Component != component || mr.Deleted || (kind != "" && mr.Kind != kind) {
				continue
			}
			if rec, err := mr.ToUnstructuredWithData(); err == nil {
				return rec
			}
			return mr.ToUnstructured()
		}
	}
	return nil
}

func pathTemplate(path string) string { return "{." + strings.TrimPrefix(path, ".") + "}" }

// readPath is the value at path, a string as it is and anything else as JSON. An empty string is not a value yet: an API
// keeps a required field so until its controller fills it in.
func readPath(obj map[string]any, path string) (string, error) {
	jp := jsonpath.New("output").AllowMissingKeys(true)
	if err := jp.Parse(pathTemplate(path)); err != nil {
		return "", err
	}
	found, err := jp.FindResults(obj)
	if err != nil {
		return "", err
	}
	if len(found) == 0 || len(found[0]) == 0 || !found[0][0].CanInterface() || found[0][0].Interface() == nil {
		return "", fmt.Errorf("%s is not set yet", path)
	}
	value, ok := found[0][0].Interface().(string)
	if !ok {
		var b bytes.Buffer
		if err := json.NewEncoder(&b).Encode(found[0][0].Interface()); err != nil {
			return "", err
		}
		value = strings.TrimSpace(b.String())
	}
	if value == "" {
		return "", fmt.Errorf("%s is not set yet", path)
	}
	if len(value) > outputLimit {
		return "", fmt.Errorf("%s is over %d bytes", path, outputLimit)
	}
	return value, nil
}
