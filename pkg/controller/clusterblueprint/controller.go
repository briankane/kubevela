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

// Package clusterblueprint publishes ClusterPlanes and ClusterBlueprints and sets up what a SpokeCluster's blueprintRef names
// on that cluster.
package clusterblueprint

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	velaevent "github.com/crossplane/crossplane-runtime/v2/pkg/event"
	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/tools/record"
	"k8s.io/klog/v2"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	core "github.com/oam-dev/kubevela/pkg/controller/core.oam.dev"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/placeagain"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const (
	// Finalizer lets what a cluster was given be let go before its SpokeCluster goes.
	Finalizer = "cluster.oam.dev/blueprint"
	// retry is how soon a cluster with planes on their way is looked at again.
	retry = 10 * time.Second
	// takingDown is how soon a cluster that is taken down is looked at again: each plane takes a few looks.
	takingDown = 2 * time.Second
	// clustersAtOnce bounds the clusters worked on together.
	clustersAtOnce = 8
)

// Reconciler brings each SpokeCluster, or each SharedInfrastructure, to the blueprint it names.
type Reconciler struct {
	// Shared has it reconcile SharedInfrastructures.
	Shared bool
	Client client.Client
	// Reader reads the hub past the cache. Nil reads with Client.
	Reader    client.Reader
	Deliverer Deliverer
	Recorder  record.EventRecorder
	// InProject reports whether a namespace is a project's. Nil where there are no projects.
	InProject func(ctx context.Context, namespace string) bool
	// HubVersion is the hub's Kubernetes.
	HubVersion string
	// Operations is whether the deletion of a SpokeCluster may wait for an Operation.
	Operations bool
	// Triggers runs the triggers of the planes that clusters were sent. Nil runs none.
	Triggers *Triggers
}

// Reconcile implements reconcile.Reconciler.
func (r *Reconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	res, err := r.reconcile(ctx, req)
	if apierrors.IsConflict(err) {
		// The connect controller wrote the same SpokeCluster meanwhile.
		return reconcile.Result{RequeueAfter: time.Second}, nil
	}
	return res, err
}

func (r *Reconciler) reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	sc, shared, err := r.get(ctx, req.NamespacedName)
	if err != nil {
		if apierrors.IsNotFound(err) {
			r.Triggers.Remove(r.Shared, req.NamespacedName)
		}
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	letGo := false
	defer func() {
		if letGo {
			r.Triggers.Remove(r.Shared, req.NamespacedName)
			return
		}
		r.Triggers.Sync(ctx, sc, shared)
	}()
	fleet, err := clusterrequires.Load(ctx, r.Client, sc.Namespace)
	if err != nil {
		return reconcile.Result{}, err
	}
	if sc.DeletionTimestamp != nil {
		planes := controllerutil.ContainsFinalizer(sc, Finalizer)
		if !planes && !controllerutil.ContainsFinalizer(sc, v1beta1.SpokeClusterRemovalFinalizer) {
			return reconcile.Result{}, nil
		}
		var why string
		if planes {
			if why, err = r.wanted(ctx, sc, fleet); err != nil {
				return reconcile.Result{}, err
			}
		} else {
			why = r.inUse(sc, fleet, "", "")
		}
		if why != "" {
			next := sc.Status.DeepCopy()
			stays(sc, next, v1beta1.SpokeDegraded, "deletion blocked: "+why)
			return reconcile.Result{RequeueAfter: retry}, r.write(ctx, sc, next)
		}
		if held, err := r.holdRemoval(ctx, sc); err != nil || held {
			return reconcile.Result{RequeueAfter: retry}, err
		}
		letGo = true
		if !planes {
			return reconcile.Result{}, nil
		}
		if (shared != nil && shared.Spec.DeletionPolicy != v1beta1.SharedDeletionPolicyOrphan) || (shared == nil && sc.TakesDown()) {
			if left, err := r.takeDown(ctx, sc); err != nil || left {
				return reconcile.Result{RequeueAfter: takingDown}, err
			}
		}
		// Letting go of a cluster leaves it running as it is.
		if err := r.Deliverer.Forget(ctx, sc); err != nil {
			return reconcile.Result{}, err
		}
		return reconcile.Result{}, client.IgnoreNotFound(r.finalizer(ctx, sc, Finalizer, controllerutil.RemoveFinalizer))
	}
	if shared == nil {
		if err := r.mayHold(ctx, sc); err != nil {
			return reconcile.Result{}, client.IgnoreNotFound(err)
		}
		if err := r.endUpgrades(ctx, sc); err != nil {
			return reconcile.Result{}, client.IgnoreNotFound(err)
		}
	}
	if sc.Spec.BlueprintRef == nil && shared == nil && !controllerutil.ContainsFinalizer(sc, Finalizer) {
		return reconcile.Result{}, nil
	}
	if !controllerutil.ContainsFinalizer(sc, Finalizer) {
		if err := r.finalizer(ctx, sc, Finalizer, controllerutil.AddFinalizer); err != nil {
			return reconcile.Result{}, err
		}
	}
	if ctrlrec.IsPaused(sc) {
		return reconcile.Result{}, nil
	}
	if err := clusterplane.Answer(ctx, r.Client, r.Reader, sc); err != nil {
		return reconcile.Result{}, client.IgnoreNotFound(err)
	}
	next := sc.Status.DeepCopy()
	if !connected(sc) && sc.Spec.Mode != v1beta1.SpokeClusterModeProvision {
		if sc.Spec.BlueprintRef != nil {
			// Its credential may read them.
			next.Shared = fleet.Uses(sc.Spec.Shared, sc.Status.Shared)
		}
		next.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthUnknown, Message: "cluster not connected"}
		if h := sc.Status.Health; h != nil {
			next.Health.PlanesHealthy, next.Health.PlanesTotal, next.Health.LastPulledAt = h.PlanesHealthy, h.PlanesTotal, h.LastPulledAt
		}
		return reconcile.Result{}, r.write(ctx, sc, next)
	}
	if (sc.Spec.BlueprintRef != nil || shared != nil) && r.InProject != nil && r.InProject(ctx, sc.Namespace) {
		// Planes render and apply as KubeVela, which a project is not.
		what := "blueprints"
		if shared != nil {
			what = "shared infrastructure"
		}
		next.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeDegraded,
			Message: "namespace " + sc.Namespace + " belongs to a project: " + what + " can only be used from a platform namespace"}
		return reconcile.Result{}, r.write(ctx, sc, next)
	}
	if shared != nil {
		return r.setUp(ctx, sc, shared, fleet, next)
	}
	pub, err := loadPublished(ctx, r.Client, client.InNamespace(sc.Namespace))
	if err != nil {
		return reconcile.Result{}, err
	}
	var want []v1beta1.ClusterBlueprintPlane
	revision := ""
	reads := others{}
	find := func(p v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error) {
		return pub.plane(sc.Namespace, p.Ref)
	}
	if sc.Spec.BlueprintRef == nil {
		if why := r.inUse(sc, fleet, "", ""); why != "" {
			stays(sc, next, v1beta1.SpokeDegraded, "can't detach the blueprint: "+why)
			return r.unmoved(ctx, sc, next, retry)
		}
		why, err := r.takesAway(ctx, sc, "")
		if err != nil {
			return reconcile.Result{}, err
		}
		if why != "" {
			stays(sc, next, v1beta1.SpokeDegraded, "can't detach the blueprint: "+why)
			return r.unmoved(ctx, sc, next, retry)
		}
	}
	if ref := sc.Spec.BlueprintRef; ref != nil {
		rev, err := pub.blueprint(sc.Namespace, v1beta1.BlueprintReference{Name: ref.Name, Revision: sc.Assigned()})
		if err != nil {
			why := err.Error()
			bp := &v1beta1.ClusterBlueprint{}
			if r.Client.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: ref.Name}, bp) == nil && bp.Status.LatestRevision == "" {
				if c := meta.FindStatusCondition(bp.Status.Conditions, "Published"); c != nil && c.Message != "" {
					why += ": " + c.Message
				}
			}
			next.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeDegraded, Message: why}
			return r.unmoved(ctx, sc, next, 0)
		}
		revision, want = rev.Name, inStages(inOrder(rev.Spec.Blueprint.Planes), find)
		if why := misfit(sc, revision, want, find); why != "" {
			stays(sc, next, v1beta1.SpokeDegraded, why)
			return r.unmoved(ctx, sc, next, 0)
		}
		if at := sc.Status.DispatchedRevision; at != "" && at != revision {
			if why := r.inUse(sc, fleet, ref.Name, revision); why != "" {
				stays(sc, next, v1beta1.SpokeDegraded, "not updated to "+revision+": "+why)
				return r.unmoved(ctx, sc, next, retry)
			}
			why, err := r.takesAway(ctx, sc, revision)
			if err != nil {
				return reconcile.Result{}, err
			}
			if why != "" {
				stays(sc, next, v1beta1.SpokeDegraded, "not updated to "+revision+": "+why)
				return r.unmoved(ctx, sc, next, retry)
			}
		}
		onCluster, onHub := clusterplane.NeedsKubernetes(rev.Spec.Blueprint, find)
		reads.old = map[v1beta1.ClusterPlaneStage]string{v1beta1.ClusterPlaneDeploy: onCluster.Problem(clusterplane.VersionOf(sc), "the cluster"), v1beta1.ClusterPlaneProvision: onHub.Problem(r.HubVersion, "the hub")}
		if at := sc.Status.DispatchedRevision; at != "" && at != revision && connected(sc) {
			if why := cmp.Or(reads.old[v1beta1.ClusterPlaneProvision], reads.old[v1beta1.ClusterPlaneDeploy]); why != "" {
				stays(sc, next, v1beta1.SpokeDegraded, "not updated to "+revision+": "+why)
				return r.unmoved(ctx, sc, next, retry)
			}
		}
		if at := (v1beta1.BlueprintReference{Name: ref.Name, Revision: revision}); sc.Status.AssignedBlueprint == nil || *sc.Status.AssignedBlueprint != at {
			// Said before anything is sent, and only where no rollout has assigned another since the cluster was read.
			was := sc.DeepCopy()
			sc.Status.AssignedBlueprint = &at
			if err := clusterrequires.PatchStatus(ctx, r.Client, sc, was, true); err != nil {
				return reconcile.Result{}, client.IgnoreNotFound(err)
			}
			next.AssignedBlueprint = &at
		}
		all, held, err := r.requirements(ctx, sc, pub, fleet, rev)
		if apierrors.IsNotFound(err) || apierrors.IsConflict(err) {
			return reconcile.Result{}, err
		}
		if err != nil {
			next.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeDegraded, Message: err.Error()}
			return r.unmoved(ctx, sc, next, retry)
		}
		next.Requirements = all
		next.Shared = fleet.Uses(sc.Spec.Shared, sc.Status.Shared)
		if why, err := MissingShared(sc.Spec, rev); err != nil || why != "" {
			if err != nil {
				why = err.Error()
			}
			stays(sc, next, v1beta1.SpokeDegraded, why)
			return r.unmoved(ctx, sc, next, 0)
		}
		if why := clusterrequires.Unready(next.Shared, revision == sc.Status.DispatchedRevision); why != "" {
			held = strings.TrimPrefix(held+"; "+why, "; ")
		}
		if held != "" {
			stays(sc, next, v1beta1.SpokeProgressing, "waiting to receive "+revision+": "+held)
			return r.unmoved(ctx, sc, next, retry)
		}
		// Once it is sent this revision, only what that requires counts.
		next.Requirements = slices.DeleteFunc(all, func(e v1beta1.SpokeClusterRequirement) bool { return e.Revision != revision })
		reads.requires = clusterrequires.Values(next.Requirements)
		if want, err = clusterplane.Valued(sc, want, next.Shared); err != nil {
			stays(sc, next, v1beta1.SpokeDegraded, err.Error())
			return r.unmoved(ctx, sc, next, 0)
		}
		if at := sc.Status.DispatchedRevision; at != "" && at != revision {
			why, err := clusterplane.NeedsNew(ctx, r.Client, sc, revision, next.Shared, reads.requires)
			if err != nil {
				return reconcile.Result{}, err
			}
			if why != "" {
				next.Requirements, next.NeedsReplacement = all, why
				stays(sc, next, v1beta1.SpokeDegraded, "not updated to "+revision+", which needs a new cluster: "+why)
				return r.unmoved(ctx, sc, next, 0)
			}
			if why, err = r.holdUpgrade(ctx, sc, revision); err != nil {
				return reconcile.Result{}, client.IgnoreNotFound(err)
			}
			if why != "" {
				next.Requirements = all
				stays(sc, next, v1beta1.SpokeProgressing, "waiting to receive "+revision+": "+why)
				return r.unmoved(ctx, sc, next, retry)
			}
		}
	}
	pass, err := r.Deliverer.Open(ctx, sc)
	if err != nil {
		return reconcile.Result{}, err
	}
	statuses, kept, err := r.deliver(ctx, sc, find, pub.planes, pass, want, reads)
	if err != nil {
		return reconcile.Result{}, err
	}
	next.NeedsReplacement = strings.Join(kept, "; ")
	healthy := 0
	for _, s := range statuses {
		if s.Phase == v1beta1.SpokePlaneHealthy {
			healthy++
		}
	}
	leaving := r.remove(ctx, sc, pass, want, func(stage v1beta1.ClusterPlaneStage) bool {
		// The planes that go on the cluster wait for it to be connected, and that for what else makes it.
		return healthy == len(want) || (stage == v1beta1.ClusterPlaneProvision && !everSent(sc) && unmade(statuses) == "")
	})
	if sc.Spec.BlueprintRef == nil && len(leaving) == 0 {
		if err := r.Deliverer.Forget(ctx, sc); err != nil {
			return reconcile.Result{}, err
		}
		next.AssignedBlueprint, next.DispatchedRevision, next.Health, next.Planes, next.Requirements, next.Shared = nil, "", nil, nil, nil, nil
		next.DispatchedAt = nil
		next.NeedsReplacement = ""
		if err := r.write(ctx, sc, next); err != nil {
			return reconcile.Result{}, err
		}
		return reconcile.Result{}, client.IgnoreNotFound(r.finalizer(ctx, sc, Finalizer, controllerutil.RemoveFinalizer))
	}
	if next.DispatchedRevision != revision {
		next.DispatchedAt = ptr.To(metav1.Now().Rfc3339Copy())
	}
	next.DispatchedRevision, next.Planes = revision, slices.Concat(statuses, leaving)
	next.Health = health(statuses, healthy)
	if connected(sc) {
		now := metav1.Now()
		next.Health.LastPulledAt = &now
	} else if h := sc.Status.Health; h != nil {
		next.Health.LastPulledAt = h.LastPulledAt
	}
	if !connected(sc) && everSent(sc) && unmade(statuses) == "" {
		next.Health.Status, next.Health.Message = v1beta1.SpokeHealthUnknown, "cluster not connected"
	}
	if err := r.write(ctx, sc, next); err != nil {
		return reconcile.Result{}, err
	}
	again := resync
	if healthy < len(want) || len(leaving) > 0 {
		again = retry
	}
	return reconcile.Result{RequeueAfter: sooner(again, pass.Next())}, nil
}

// others is what planes read that is not the cluster's own.
type others struct {
	// requires is what the clusters that this one requires gave, and shared what the SharedInfrastructure did.
	requires, shared map[string]any
	// old says for each stage why the Kubernetes there is too old for its planes, or not known.
	old map[v1beta1.ClusterPlaneStage]string
}

// deliver brings the wanted planes to the cluster in order, each once those it depends on are healthy there. find reads what
// a plane is, and planes are all that are published, by <namespace>/<name>. It says which planes that make the cluster stay as
// they were made, since it takes a new cluster to have them otherwise.
func (r *Reconciler) deliver(ctx context.Context, sc *v1beta1.SpokeCluster, find func(p v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error), planes map[string]*v1beta1.ClusterPlaneRevision, pass Pass, want []v1beta1.ClusterBlueprintPlane, from others) (out []v1beta1.SpokeClusterPlane, kept []string, err error) {
	out = make([]v1beta1.SpokeClusterPlane, 0, len(want))
	healthy, outputs := map[string]bool{}, map[string]any{}
	for _, p := range want {
		was := planeStatus(sc.Status.Planes, p.Name)
		rev, err := find(p)
		stage := was.Stage
		if err == nil && !clusterrequires.IsShared(sc) {
			stage = rev.Spec.Plane.StageOf()
		}
		// Until another revision is sent, what is there is what was sent last.
		s := v1beta1.SpokeClusterPlane{Name: p.Name, Stage: stage, Revision: was.Revision, Given: was.Given, Outputs: was.Outputs, Sources: was.Sources, Components: was.Components}
		if !reached(sc, stage) {
			s.Phase, s.Message = v1beta1.SpokePlaneWaiting, unreached
			if was.Run != nil {
				// How it was when the hub last saw it.
				s.Phase, s.Message = was.Phase, was.Message
			}
			out = append(out, s)
			continue
		}
		if why := from.old[stage]; why != "" && was.Run == nil {
			s.Phase, s.Message = v1beta1.SpokePlaneWaiting, why
			out = append(out, s)
			continue
		}
		waits := ""
		if stage == v1beta1.ClusterPlaneDeploy {
			waits = unmade(out)
		}
		if i := slices.IndexFunc(p.DependsOn, func(d string) bool { return !healthy[d] }); i >= 0 && waits == "" {
			waits = p.DependsOn[i]
		}
		if waits != "" {
			s.Phase, s.Message = v1beta1.SpokePlaneWaiting, "waiting for plane "+waits
			if _, err := pass.Keep(ctx, p.Name); err != nil {
				return nil, nil, err
			}
			out = append(out, s)
			continue
		}
		reads := map[string]any{}
		for _, d := range p.DependsOn {
			reads[d] = outputs[d]
		}
		given := map[string]any(nil)
		if err == nil && stage == v1beta1.ClusterPlaneProvision {
			on := clusterplane.Reads(sc, reads, from.requires)
			why := ""
			if clusterplane.Made(sc) && was.Run != nil {
				why, err = clusterplane.Unfit(was, planes[sc.Namespace+"/"+was.Revision], rev, p.Properties, on)
			}
			if why != "" {
				kept = append(kept, why)
				got, err := pass.Keep(ctx, p.Name)
				if err != nil {
					return nil, nil, err
				}
				s.Phase, s.Message = was.Phase, was.Message
				if got.Phase != "" {
					s.Phase, s.Message, s.Components, s.Sources = got.Phase, got.Message, got.Components, got.Sources
				}
				if s.Phase == v1beta1.SpokePlaneHealthy {
					healthy[p.Name], outputs[p.Name] = true, asAny(s.Outputs)
				}
				out = append(out, s)
				continue
			}
			if err == nil {
				given, err = clusterplane.Given(rev.Spec.Plane, p.Properties, on)
			}
		}
		d := Delivery{}
		if err == nil {
			d, err = r.workOut(ctx, sc, rev, p, reads, from)
		}
		if apierrors.IsConflict(err) || apierrors.IsAlreadyExists(err) {
			return nil, nil, err
		}
		got := Delivered{}
		if err == nil {
			got, err = pass.Deliver(ctx, d)
		}
		if apierrors.IsConflict(err) {
			return nil, nil, err
		}
		if err != nil {
			s.Phase, s.Message = v1beta1.SpokePlaneFailed, err.Error()
			if _, err := pass.Keep(ctx, p.Name); err != nil {
				return nil, nil, err
			}
			out = append(out, s)
			continue
		}
		s.Revision, s.Phase, s.Message, s.Sources = d.Revision, got.Phase, got.Message, got.Sources
		s.Components = got.Components
		if s.Given = nil; given != nil {
			raw, err := json.Marshal(given)
			if err != nil {
				return nil, nil, err
			}
			s.Given = &runtime.RawExtension{Raw: raw}
		}
		if got.Phase == v1beta1.SpokePlaneHealthy {
			s.Outputs = got.Outputs
			healthy[p.Name], outputs[p.Name] = true, asAny(got.Outputs)
		}
		out = append(out, s)
	}
	return out, kept, nil
}

// workOut is what rev, a plane, comes to on the cluster. reads are the outputs of the planes it depends on.
func (r *Reconciler) workOut(ctx context.Context, sc *v1beta1.SpokeCluster, rev *v1beta1.ClusterPlaneRevision, p v1beta1.ClusterBlueprintPlane, reads map[string]any, from others) (Delivery, error) {
	spec := rev.Spec.Plane
	var values []byte
	if p.Properties != nil {
		values = p.Properties.Raw
	}
	params, err := tenancy.PlaneParameter(spec.Parameter, values)
	if err != nil {
		return Delivery{}, err
	}
	_, forCluster, err := carried(spec.Components)
	if err != nil {
		return Delivery{}, err
	}
	vars, at := readable(sc, spec.StageOf(), params, reads, from)
	d := Delivery{Plane: p.Name, Revision: rev.Name, Cluster: at, Namespace: spec.Namespace, Outputs: spec.Outputs}
	if d.Spec, err = fillIn(v1beta1.ApplicationSpec{Components: forCluster, Policies: spec.Policies, Workflow: spec.Workflow}, vars); err != nil {
		return Delivery{}, err
	}
	if d.Sensitive, err = r.sensitiveReaders(ctx, rev, d.Spec.Components); err != nil {
		return Delivery{}, err
	}
	if d.Spec.Sources, err = applicationSources(rev, vars); err != nil {
		return Delivery{}, err
	}
	if d.Expressions = len(d.Spec.Sources) > 0; d.Expressions && !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableCelExpressions) {
		return Delivery{}, errors.New("its sources need KubeVela's EnableCelExpressions feature gate")
	}
	return d, nil
}

// readable is what a plane's expressions are looked up in for sc, and the cluster that it is set up on.
func readable(sc *v1beta1.SpokeCluster, stage v1beta1.ClusterPlaneStage, params any, reads map[string]any, from others) (map[string]any, string) {
	own := map[string]any{"name": sc.Name, "labels": asAny(sc.Labels)}
	if clusterrequires.IsShared(sc) {
		return map[string]any{"context": map[string]any{"infrastructure": own, "shared": from.shared}}, multicluster.ClusterLocalName
	}
	at := sc.Name
	if stage == v1beta1.ClusterPlaneProvision {
		at = multicluster.ClusterLocalName
	}
	return map[string]any{"parameter": params, "context": map[string]any{"cluster": own, "planes": reads, "requires": from.requires}}, at
}

// remove takes off the planes that want does not have, the last delivered first and one at a time, those that make the
// cluster after those on it. Each goes once those that stay are settled for its stage. It returns those that have still to go.
func (r *Reconciler) remove(ctx context.Context, sc *v1beta1.SpokeCluster, pass Pass, want []v1beta1.ClusterBlueprintPlane, settled func(stage v1beta1.ClusterPlaneStage) bool) []v1beta1.SpokeClusterPlane {
	var out []v1beta1.SpokeClusterPlane
	blocked := ""
	all := pass.Planes()
	slices.Reverse(all)
	slices.SortStableFunc(all, func(a, b string) int { return cmp.Compare(rank(stageOf(sc, a)), rank(stageOf(sc, b))) })
	for _, name := range all {
		if slices.ContainsFunc(want, func(p v1beta1.ClusterBlueprintPlane) bool { return p.Name == name }) {
			continue
		}
		s := planeStatus(sc.Status.Planes, name)
		s.Name = name
		var by []string
		if sc.DeletionTimestamp == nil {
			// What is still on a cluster that goes, goes with it.
			by = holders(sc, name)
		}
		if blocked == "" && !settled(s.Stage) {
			blocked = "waiting for the blueprint's planes to be healthy"
		}
		if !reached(sc, s.Stage) {
			s.Message, blocked = unreached, "waiting for removal of plane "+name
			out = append(out, s)
			continue
		}
		switch {
		case len(by) > 0 && s.Phase != v1beta1.SpokePlaneRemoving:
			s.Phase, s.Message = v1beta1.SpokePlaneHeld, "still used by "+strings.Join(by, ", ")
			blocked = "waiting for removal of plane " + name
			r.keep(ctx, sc, pass, name)
		case blocked != "":
			s.Phase, s.Message = v1beta1.SpokePlaneWaiting, blocked
			r.keep(ctx, sc, pass, name)
		case s.Phase != v1beta1.SpokePlaneRemoving:
			// Said before anything goes, so nobody starts using it.
			s.Phase, s.Message = v1beta1.SpokePlaneRemoving, ""
			blocked = "waiting for removal of plane " + name
		default:
			gone, err := pass.Remove(ctx, name)
			if gone && err == nil {
				continue
			}
			s.Message = "waiting for resources to be deleted"
			if err != nil {
				s.Message = err.Error()
			}
			blocked = "waiting for removal of plane " + name
		}
		out = append(out, s)
	}
	return out
}

// keep has planes stay as they were delivered last: all there are, where none is named.
func (r *Reconciler) keep(ctx context.Context, sc *v1beta1.SpokeCluster, pass Pass, planes ...string) {
	if len(planes) == 0 {
		planes = pass.Planes()
	}
	for _, plane := range planes {
		if !reached(sc, stageOf(sc, plane)) {
			continue
		}
		if _, err := pass.Keep(ctx, plane); err != nil {
			klog.ErrorS(err, "Cannot keep a plane as it is", "cluster", klog.KObj(sc), "plane", plane)
		}
	}
}

// unmoved writes next for a cluster that is not to be given anything new, and keeps what it has. It is looked at again after
// again, or once something about it changes where that is 0.
func (r *Reconciler) unmoved(ctx context.Context, sc *v1beta1.SpokeCluster, next *v1beta1.SpokeClusterStatus, again time.Duration) (reconcile.Result, error) {
	pass, err := r.Deliverer.Open(ctx, sc)
	if err != nil {
		return reconcile.Result{}, err
	}
	r.keep(ctx, sc, pass)
	return reconcile.Result{RequeueAfter: sooner(again, pass.Next())}, r.write(ctx, sc, next)
}

// sooner is the shorter of two waits, either of which may be 0 for none.
func sooner(a, b time.Duration) time.Duration {
	if a == 0 || b == 0 {
		return max(a, b)
	}
	return min(a, b)
}

// holders are who still uses a plane on sc.
func holders(sc *v1beta1.SpokeCluster, plane string) []string {
	var out []string
	for _, key := range slices.Sorted(maps.Keys(sc.Annotations)) {
		who, ok := strings.CutPrefix(key, v1beta1.AnnotationHoldPlanesPrefix)
		if ok && slices.ContainsFunc(strings.Split(sc.Annotations[key], ","), func(p string) bool { return strings.TrimSpace(p) == plane }) {
			out = append(out, who)
		}
	}
	return out
}

func planeStatus(all []v1beta1.SpokeClusterPlane, name string) v1beta1.SpokeClusterPlane {
	for _, s := range all {
		if s.Name == name {
			return *s.DeepCopy()
		}
	}
	return v1beta1.SpokeClusterPlane{}
}

func asAny(in map[string]string) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// health sums the blueprint's planes up.
func health(all []v1beta1.SpokeClusterPlane, healthy int) *v1beta1.SpokeClusterHealth {
	out := &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy, PlanesHealthy: healthy, PlanesTotal: len(all)}
	for _, s := range all {
		bad := s.Phase == v1beta1.SpokePlaneFailed || s.Phase == v1beta1.SpokePlaneDegraded
		if s.Phase == v1beta1.SpokePlaneHealthy || out.Status == v1beta1.SpokeDegraded || (out.Status == v1beta1.SpokeProgressing && !bad) {
			continue
		}
		out.Status, out.Message = v1beta1.SpokeProgressing, fmt.Sprintf("plane %s: %s", s.Name, s.Message)
		if bad {
			out.Status = v1beta1.SpokeDegraded
		}
	}
	return out
}

// changedSince is whether sc's pool changed it after the last look that is on record.
func changedSince(sc *v1beta1.SpokeCluster) bool {
	at, err := time.Parse(time.RFC3339, sc.Annotations[v1beta1.AnnotationPoolMemberChanged])
	return err == nil && sc.Status.Health != nil && sc.Status.Health.LastPulledAt != nil && sc.Status.Health.LastPulledAt.Time.Before(at)
}

// write puts next's blueprint fields on sc, and only those: the connect controller writes the rest of the status. The time
// of the last look alone is written once in a resync, or each time where a rollout waits for the cluster to be healthy.
// How the planes' runs are is not next's to say, but the Deliverer's.
func (r *Reconciler) write(ctx context.Context, sc *v1beta1.SpokeCluster, next *v1beta1.SpokeClusterStatus) error {
	was := sc.DeepCopy()
	sc.Status.AssignedBlueprint, sc.Status.DispatchedRevision, sc.Status.Health = next.AssignedBlueprint, next.DispatchedRevision, next.Health
	sc.Status.NeedsReplacement, sc.Status.DispatchedAt = next.NeedsReplacement, next.DispatchedAt
	sc.Status.Planes, sc.Status.Requirements, sc.Status.Shared = withRuns(next.Planes, was.Status.Planes), next.Requirements, next.Shared
	waitedFor := sc.Status.Rollout != nil && sc.Status.Rollout.MovedAt != nil && next.Health != nil && next.Health.Status != v1beta1.SpokeHealthy
	waitedFor = waitedFor || changedSince(was)
	if a, b := was.Status.Health, sc.Status.Health; !waitedFor && a != nil && b != nil && a.LastPulledAt != nil && b.LastPulledAt != nil && b.LastPulledAt.Sub(a.LastPulledAt.Time) < resync-time.Minute {
		same := was.Status.DeepCopy()
		same.Health.LastPulledAt = b.LastPulledAt
		if equality.Semantic.DeepEqual(same, &sc.Status) {
			sc.Status = was.Status
			return nil
		}
	}
	if equality.Semantic.DeepEqual(was.Status, sc.Status) {
		return nil
	}
	// This comes first, so that one that fails is tried again: the plane is not on record as healthy yet.
	if err := r.placeWaiting(ctx, was, sc); err != nil {
		return err
	}
	// A plane is said to go only where nothing has held it since the cluster was read.
	if slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool {
		return p.Phase == v1beta1.SpokePlaneRemoving && planeStatus(was.Status.Planes, p.Name).Phase != v1beta1.SpokePlaneRemoving
	}) {
		return client.IgnoreNotFound(clusterrequires.PatchStatus(ctx, r.Client, sc, was, true))
	}
	if equality.Semantic.DeepEqual(was.Status.Planes, sc.Status.Planes) {
		return client.IgnoreNotFound(clusterrequires.PatchStatus(ctx, r.Client, sc, was, false))
	}
	// The planes are written as one, so whatever somebody has asked of a run meanwhile is kept.
	for attempt := 1; ; attempt++ {
		now, err := r.live(ctx, sc)
		if err != nil || now.UID != sc.UID {
			return client.IgnoreNotFound(err)
		}
		before, say := now.DeepCopy(), sc.DeepCopy()
		say.Status.Planes = withRuns(next.Planes, now.Status.Planes)
		merge(&now.Status, &was.Status, &say.Status)
		if err = clusterrequires.PatchStatus(ctx, r.Client, now, before, true); apierrors.IsConflict(err) && attempt < 5 {
			continue
		}
		if err != nil {
			return client.IgnoreNotFound(err)
		}
		if sc.ResourceVersion == before.ResourceVersion {
			sc.ResourceVersion = now.ResourceVersion
		}
		sc.Status = now.Status
		return nil
	}
}

// placeWaiting has the Applications placed again that passed the cluster over for want of a plane which is healthy in sc and
// was not in was. A run that started since the plane was sent has seen that it is there.
func (r *Reconciler) placeWaiting(ctx context.Context, was, sc *v1beta1.SpokeCluster) error {
	if clusterrequires.IsShared(sc) {
		return nil
	}
	came := map[string]bool{}
	var sent time.Time
	for _, p := range sc.Status.Planes {
		if p.Phase != v1beta1.SpokePlaneHealthy || planeStatus(was.Status.Planes, p.Name).Phase == v1beta1.SpokePlaneHealthy || p.Run == nil || p.Run.Status.Workflow == nil {
			continue
		}
		came[p.Name] = true
		if at := p.Run.Status.Workflow.StartTime.Time; at.After(sent) {
			sent = at
		}
	}
	if len(came) == 0 {
		return nil
	}
	record, err := placeagain.Record(ctx, r.Client, sc.Name)
	if err != nil || record == nil {
		return err
	}
	there, err := planeneeds.On(ctx, r.Client, sc)
	if err != nil {
		return err
	}
	var failed error
	err = placeagain.Run(ctx, r.Client, sent, func(app *v1beta1.Application) bool {
		if app.Status.LatestRevision == nil || slices.Contains(there, client.ObjectKeyFromObject(app)) || !placeagain.Selects(ctx, r.Client, app, record) {
			return false
		}
		rev := &v1beta1.ApplicationRevision{}
		if err := r.Client.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
			failed = errors.Join(failed, client.IgnoreNotFound(err))
			return false
		}
		return slices.ContainsFunc(planeneeds.Of(rev), func(n planeneeds.Need) bool { return came[n.Plane] })
	})
	return errors.Join(err, failed)
}

// merge has into say what of the blueprint's fields say has other than was.
func merge(into, was, say *v1beta1.SpokeClusterStatus) {
	if !equality.Semantic.DeepEqual(was.AssignedBlueprint, say.AssignedBlueprint) {
		into.AssignedBlueprint = say.AssignedBlueprint
	}
	into.DispatchedRevision, into.DispatchedAt, into.Health, into.Planes = say.DispatchedRevision, say.DispatchedAt, say.Health, say.Planes
	into.Requirements, into.Shared = say.Requirements, say.Shared
}

// withRuns is planes with the runs that is has. One that still has a run stays, whether or not planes has it.
func withRuns(planes, is []v1beta1.SpokeClusterPlane) []v1beta1.SpokeClusterPlane {
	out := slices.Clone(planes)
	for i := range out {
		out[i].Run = planeStatus(is, out[i].Name).Run
	}
	for _, p := range is {
		if p.Run != nil && !slices.ContainsFunc(planes, func(o v1beta1.SpokeClusterPlane) bool { return o.Name == p.Name }) {
			out = append(out, p)
		}
	}
	return out
}

// live is sc as it is on the hub now.
func (r *Reconciler) live(ctx context.Context, sc *v1beta1.SpokeCluster) (*v1beta1.SpokeCluster, error) {
	reader := r.Reader
	if reader == nil {
		reader = r.Client
	}
	if clusterrequires.IsShared(sc) {
		si := &v1beta1.SharedInfrastructure{}
		if err := reader.Get(ctx, client.ObjectKeyFromObject(sc), si); err != nil {
			return nil, err
		}
		return clusterrequires.Shared(si), nil
	}
	now := &v1beta1.SpokeCluster{}
	return now, reader.Get(ctx, client.ObjectKeyFromObject(sc), now)
}

// worthALook lets through the changes to a SpokeCluster that bear on its blueprint. Its probe times change all the while, and
// so do its annotations where each Tenant holds what it uses: they matter at once only to a plane that waits for its holders.
var worthALook = predicate.Funcs{UpdateFunc: func(e event.UpdateEvent) bool {
	a, ok := clusterrequires.As(e.ObjectOld)
	b, ok2 := clusterrequires.As(e.ObjectNew)
	return !ok || !ok2 || a.Generation != b.Generation || a.Status.Connection != b.Status.Connection ||
		a.Assigned() != b.Assigned() || asked(a.Status.Planes, b.Status.Planes) ||
		(b.Status.PlaneRequest != nil && !equality.Semantic.DeepEqual(a.Status.PlaneRequest, b.Status.PlaneRequest)) ||
		!maps.Equal(a.Labels, b.Labels) || (waitsForHolders(b) && !maps.Equal(a.Annotations, b.Annotations)) ||
		a.Annotations[v1beta1.AnnotationBreakRequirements] != b.Annotations[v1beta1.AnnotationBreakRequirements] ||
		(a.DeletionTimestamp == nil) != (b.DeletionTimestamp == nil)
}}

func waitsForHolders(sc *v1beta1.SpokeCluster) bool {
	return slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool { return p.Phase == v1beta1.SpokePlaneHeld })
}

// asked is whether somebody has approved, terminated or restarted the workflow of a plane between was and is.
func asked(was, is []v1beta1.SpokeClusterPlane) bool {
	return slices.ContainsFunc(is, func(p v1beta1.SpokeClusterPlane) bool {
		before := planeStatus(was, p.Name).Run
		if before == nil || p.Run == nil || before.Status.Workflow == nil {
			return false
		}
		a, b := before.Status.Workflow, p.Run.Status.Workflow
		return b == nil || (a.Suspend && !b.Suspend) || (a.Finished && !b.Finished) || (!a.Terminated && b.Terminated)
	})
}

// ofTrackers looks again at the cluster whose plane a deleted ResourceTracker was of.
func (r *Reconciler) ofTrackers() handler.EventHandler {
	return handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		uid := o.GetLabels()[oam.LabelAppUID]
		all, err := r.mine(ctx, o.GetLabels()[oam.LabelAppNamespace])
		if err != nil || uid == "" {
			return nil
		}
		for i := range all {
			if string(all[i].UID) == uid {
				return []reconcile.Request{{NamespacedName: client.ObjectKeyFromObject(&all[i])}}
			}
		}
		return nil
	})
}

// SetupWithManager watches the clusters and the revisions they follow.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	following := handler.EnqueueRequestsFromMapFunc(func(ctx context.Context, o client.Object) []reconcile.Request {
		all, err := r.mine(ctx, o.GetNamespace())
		if err != nil {
			return nil
		}
		var out []reconcile.Request
		for i := range all {
			if all[i].Spec.BlueprintRef != nil {
				out = append(out, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&all[i])})
			}
		}
		return out
	})
	name, of := "clusterblueprint", client.Object(&v1beta1.SpokeCluster{})
	if r.Shared {
		name, of = "sharedinfrastructure", &v1beta1.SharedInfrastructure{}
	}
	b := ctrl.NewControllerManagedBy(mgr).Named(name).
		WithOptions(controller.Options{MaxConcurrentReconciles: clustersAtOnce}).
		For(of, builder.WithPredicates(worthALook)).
		Watches(&v1beta1.SpokeCluster{}, r.consumers()).
		Watches(&v1beta1.SharedInfrastructure{}, r.consumers()).
		Watches(&v1beta1.ClusterBlueprintRevision{}, following).
		Watches(&v1beta1.ClusterPlaneRevision{}, following).
		Watches(&v1beta1.ResourceTracker{}, r.ofTrackers(), builder.WithPredicates(predicate.Funcs{
			CreateFunc: func(event.CreateEvent) bool { return false }, UpdateFunc: func(event.UpdateEvent) bool { return false },
			GenericFunc: func(event.GenericEvent) bool { return false }}))
	if r.Operations && !r.Shared {
		b = b.Watches(&v2alpha1.Operation{}, handler.EnqueueRequestsFromMapFunc(changedCluster)).
			Watches(&v1beta1.ClusterRollout{}, handler.EnqueueRequestsFromMapFunc(rolledOut), builder.WithPredicates(ends)).
			Watches(&v2alpha1.OperationTemplate{}, handler.EnqueueRequestsFromMapFunc(r.heldBy))
	}
	return b.Complete(r)
}

// Admit refuses an Application as the admission webhook would. was is what it was before, or nil.
type Admit func(ctx context.Context, app, was *v1beta1.Application) error

// Setup adds the controllers to the manager. Triggers need Operations, and webhooks to say who may start them. admit is nil
// where Applications are admitted unchecked.
func Setup(mgr ctrl.Manager, args core.Args, operations, webhooks bool, admit Admit) error {
	off := ""
	switch {
	case !operations:
		off = "Operations are not enabled in KubeVela"
	case !webhooks:
		off = "KubeVela's admission webhooks are not enabled"
	}
	triggers, err := NewTriggers(mgr, off)
	if err != nil {
		return err
	}
	if err := (&Publisher{Client: mgr.GetClient(), Live: mgr.GetAPIReader()}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (&Elsewhere{Client: mgr.GetClient()}).SetupWithManager(mgr); err != nil {
		return err
	}
	if err := (&Follower{Client: mgr.GetClient()}).SetupWithManager(mgr); err != nil {
		return err
	}
	recorder := velaevent.NewAPIRecorder(mgr.GetEventRecorderFor("clusterblueprint"))
	planes := &Deployer{Client: mgr.GetClient(), Reader: mgr.GetAPIReader(), Recorder: recorder, Admit: admit,
		Engine: application.NewReconciler(mgr.GetClient(), mgr.GetAPIReader(), mgr.GetScheme(), recorder, args)}
	dc, err := discovery.NewDiscoveryClientForConfig(mgr.GetConfig())
	if err != nil {
		return err
	}
	hub, err := dc.ServerVersion()
	if err != nil {
		return fmt.Errorf("failed to read the version of the hub: %w", err)
	}
	for _, shared := range []bool{false, true} {
		if err := (&Reconciler{Shared: shared, Client: mgr.GetClient(), Reader: mgr.GetAPIReader(), Deliverer: planes, InProject: InProject,
			Triggers: triggers, Operations: operations, HubVersion: hub.GitVersion,
			Recorder: mgr.GetEventRecorderFor("clusterblueprint")}).SetupWithManager(mgr); err != nil {
			return err
		}
	}
	return nil
}

// InProject says whether namespace is a project's.
func InProject(ctx context.Context, namespace string) bool {
	if auth.ProjectIdentity == nil {
		return false
	}
	_, yes := auth.ProjectIdentity(ctx, namespace)
	return yes
}
