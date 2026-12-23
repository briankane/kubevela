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

package tenancy

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// blueprintReport is what syncBlueprints found, for the Tenants' and Projects' status.
type blueprintReport struct {
	health     map[string][]v1alpha1.BlueprintStatus
	problems   map[string][]string
	leftByMove map[string][]v1alpha1.ObjectRef
}

// publish records each TenantBlueprint's spec as a revision of its version. A version already published with
// another spec keeps the published one and says so: a published version does not change.
func (r *Reconciler) publish(ctx context.Context) (tenancy.Blueprints, error) {
	var list v1alpha1.TenantBlueprintList
	if err := r.Client.List(ctx, &list); err != nil {
		return nil, err
	}
	bs := tenancy.Blueprints{}
	for i := range list.Items {
		b := &list.Items[i]
		bs[tenancy.BlueprintKey(b)] = b
		hash := tenancy.SpecHash(b.Spec)
		next := b.Status.DeepCopy()
		cond := metav1.Condition{Type: "Published", Status: metav1.ConditionTrue, Reason: "Published", ObservedGeneration: b.Generation,
			Message: "version " + b.Spec.Version}
		found := false
		for _, rev := range next.Revisions {
			if rev.Version == b.Spec.Version {
				found = true
				if rev.Hash != hash {
					cond.Status, cond.Reason = metav1.ConditionFalse, "VersionChanged"
					cond.Message = fmt.Sprintf("version %s is published with another spec; a change needs a new version", b.Spec.Version)
				}
			}
		}
		if !found {
			next.Revisions = append(next.Revisions, v1alpha1.BlueprintRevision{Version: b.Spec.Version, Hash: hash, CreatedAt: metav1.Now(), Spec: b.Spec})
		}
		meta.SetStatusCondition(&next.Conditions, cond)
		if !reflect.DeepEqual(&b.Status, next) {
			b.Status = *next
			if err := r.Client.Status().Update(ctx, b); err != nil {
				return nil, err
			}
		}
	}
	return bs, nil
}

// syncBlueprints brings the stamped Applications in step with the tenants' blueprints. What a move left on a cluster in
// problems is released once the cluster is back in step.
func (r *Reconciler) syncBlueprints(ctx context.Context, st *loaded, plan tenancy.Plan, problems map[string]string) (*blueprintReport, error) {
	rep := &blueprintReport{health: map[string][]v1alpha1.BlueprintStatus{}, problems: map[string][]string{}, leftByMove: map[string][]v1alpha1.ObjectRef{}}
	bs, err := r.publish(ctx)
	if err != nil {
		return nil, err
	}
	destinations := map[string][]string{}
	for name, res := range plan.Projects {
		destinations[name] = res.Destinations
	}
	desired, unstamped := tenancy.Stamps(st.tenants, st.projects, destinations, bs)
	// A blueprint that cannot be stamped right now keeps what it stamped before.
	held := map[string]bool{}
	for _, p := range unstamped {
		rep.problems[p.Tenant] = append(rep.problems[p.Tenant], p.Blueprint+": "+p.Reason)
		held[p.Tenant+"|"+p.Blueprint] = true
	}
	var have v1beta1.ApplicationList
	if err := r.Client.List(ctx, &have, client.HasLabels{tenancy.LabelBlueprint}); err != nil {
		return nil, err
	}
	existing := map[string]*v1beta1.Application{}
	for i := range have.Items {
		existing[tenancy.StampKey(&have.Items[i])] = &have.Items[i]
	}
	want := map[string]bool{}
	for _, s := range desired {
		key := s.Namespace + "/" + s.Name
		want[key] = true
		app, err := r.applyStamp(ctx, s, existing[key], st)
		if err != nil {
			return nil, err
		}
		existing[key] = app
	}
	for _, key := range keys(existing) {
		app := existing[key]
		if want[key] || app.DeletionTimestamp != nil || held[app.Labels[tenancy.LabelTenant]+"|"+app.Labels[tenancy.LabelBlueprint]] {
			continue
		}
		if err := r.removeStamp(ctx, app, st); err != nil {
			return nil, err
		}
		delete(existing, key)
	}
	// Health per tenant, blueprint and scope; first-healthy marks the gate dispatch waits on.
	type scopeKey struct{ tenant, blueprint, revision, scope string }
	type agg struct{ total, healthy int }
	byScope := map[scopeKey]*agg{}
	for _, key := range keys(existing) {
		app := existing[key]
		if app.DeletionTimestamp != nil {
			continue
		}
		healthy := tenancy.StampHealthy(app)
		if healthy && app.Annotations[tenancy.AnnotationFirstHealthy] == "" {
			patch := client.MergeFrom(app.DeepCopy())
			metav1.SetMetaDataAnnotation(&app.ObjectMeta, tenancy.AnnotationFirstHealthy, time.Now().UTC().Format(time.RFC3339))
			if err := r.Client.Patch(ctx, app, patch); client.IgnoreNotFound(err) != nil {
				return nil, err
			}
		}
		k := scopeKey{app.Labels[tenancy.LabelTenant], app.Labels[tenancy.LabelBlueprint], app.Annotations[tenancy.AnnotationRevision], app.Labels[tenancy.LabelScope]}
		if byScope[k] == nil {
			byScope[k] = &agg{}
		}
		byScope[k].total++
		if healthy {
			byScope[k].healthy++
		}
	}
	for k, a := range byScope {
		rep.health[k.tenant] = append(rep.health[k.tenant], v1alpha1.BlueprintStatus{Name: k.blueprint, Revision: k.revision, Scope: k.scope, Healthy: a.healthy == a.total})
	}
	for _, hs := range rep.health {
		sort.Slice(hs, func(i, j int) bool { return hs[i].Name+hs[i].Scope < hs[j].Name+hs[j].Scope })
	}
	// What a previous tenant's stamps made that the new tenant's stamps do not.
	for _, pn := range keys(st.projects) {
		p := st.projects[pn]
		raw := p.Annotations[tenancy.AnnotationReleased]
		if raw == "" {
			continue
		}
		var released []v1alpha1.ObjectRef
		if err := json.Unmarshal([]byte(raw), &released); err != nil {
			klog.ErrorS(err, "Tenant controller: reading what a move released", "project", pn)
			continue
		}
		applied, settled := map[v1alpha1.ObjectRef]bool{}, true
		for _, app := range existing {
			if app.Labels[tenancy.LabelProject] != pn || app.DeletionTimestamp != nil {
				continue
			}
			if app.Status.Phase != common.ApplicationRunning {
				settled = false
			}
			for _, ref := range app.Status.AppliedResources {
				applied[objectRef(ref)] = true
			}
		}
		if !settled {
			rep.leftByMove[pn] = p.Status.LeftByMove
			continue
		}
		left := []v1alpha1.ObjectRef{}
		for _, ref := range released {
			if !applied[ref] {
				left = append(left, ref)
			}
		}
		for _, ref := range left {
			if problems[ref.Cluster] != "" {
				continue
			}
			if err := r.unmark(ctx, ref); err != nil {
				klog.ErrorS(err, "Tenant controller: releasing an object a move left behind", "project", pn, "object", ref)
			}
		}
		rep.leftByMove[pn] = left
	}
	return rep, nil
}

// unmark takes the blueprint label off an object a move left behind, so the guard no longer keeps the new tenant's
// admins from keeping or removing it.
func (r *Reconciler) unmark(ctx context.Context, ref v1alpha1.ObjectRef) error {
	obj := &unstructured.Unstructured{}
	obj.SetAPIVersion(ref.APIVersion)
	obj.SetKind(ref.Kind)
	cctx := multicluster.ContextWithClusterName(ctx, ref.Cluster)
	if err := r.Client.Get(cctx, client.ObjectKey{Namespace: ref.Namespace, Name: ref.Name}, obj); err != nil {
		return client.IgnoreNotFound(err)
	}
	if _, ok := obj.GetLabels()[tenancy.LabelBlueprint]; !ok {
		return nil
	}
	patch := client.MergeFrom(obj.DeepCopy())
	labels := obj.GetLabels()
	delete(labels, tenancy.LabelBlueprint)
	obj.SetLabels(labels)
	return client.IgnoreNotFound(r.Client.Patch(cctx, obj, patch))
}

func (r *Reconciler) applyStamp(ctx context.Context, s tenancy.Stamp, cur *v1beta1.Application, st *loaded) (*v1beta1.Application, error) {
	policy := string(v1alpha1.DeletionPolicyRetain)
	if t := st.tenants[s.Labels[tenancy.LabelTenant]]; t != nil {
		policy = string(t.DeletionPolicyOrDefault())
	}
	if cur == nil {
		app := &v1beta1.Application{
			ObjectMeta: metav1.ObjectMeta{Namespace: s.Namespace, Name: s.Name, Labels: s.Labels,
				Annotations: map[string]string{tenancy.AnnotationRevision: s.Revision, tenancy.AnnotationEndWith: policy}},
			Spec: s.Spec,
		}
		if err := r.Client.Create(ctx, app); err != nil {
			return nil, fmt.Errorf("stamping %s/%s: %w", s.Namespace, s.Name, err)
		}
		return app, nil
	}
	if reflect.DeepEqual(cur.Spec, s.Spec) && labelsInclude(cur.Labels, s.Labels) &&
		cur.Annotations[tenancy.AnnotationRevision] == s.Revision && cur.Annotations[tenancy.AnnotationEndWith] == policy {
		return cur, nil
	}
	cur.Spec = s.Spec
	for k, v := range s.Labels {
		metav1.SetMetaDataLabel(&cur.ObjectMeta, k, v)
	}
	metav1.SetMetaDataAnnotation(&cur.ObjectMeta, tenancy.AnnotationRevision, s.Revision)
	metav1.SetMetaDataAnnotation(&cur.ObjectMeta, tenancy.AnnotationEndWith, policy)
	if err := r.Client.Update(ctx, cur); err != nil {
		return nil, fmt.Errorf("updating stamp %s/%s: %w", cur.Namespace, cur.Name, err)
	}
	return cur, nil
}

// removeStamp ends a stamp no longer wanted. A project that moved out from under the naming tenant releases its old tenant's stamps without
// deleting what they made, and remembers what that was; otherwise the naming tenant's deletionPolicy decides.
func (r *Reconciler) removeStamp(ctx context.Context, app *v1beta1.Application, st *loaded) error {
	orphan := app.Annotations[tenancy.AnnotationEndWith] != string(v1alpha1.DeletionPolicyDelete)
	if pn := app.Labels[tenancy.LabelProject]; pn != "" {
		if p := st.projects[pn]; p != nil && p.DeletionTimestamp == nil && !inChain(app.Labels[tenancy.LabelTenant], tenancy.ProjectTenant(p), st) {
			orphan = true
			if err := r.release(ctx, p, app); err != nil {
				return err
			}
		}
	}
	if orphan && !containsString(app.Finalizers, oam.FinalizerOrphanResource) {
		patch := client.MergeFrom(app.DeepCopy())
		app.Finalizers = append(app.Finalizers, oam.FinalizerOrphanResource)
		if err := r.Client.Patch(ctx, app, patch); err != nil {
			return client.IgnoreNotFound(err)
		}
	}
	klog.InfoS("Tenant controller: removing a stamp", "stamp", tenancy.StampKey(app), "orphan", orphan)
	return client.IgnoreNotFound(r.Client.Delete(ctx, app))
}

// release adds what app made to the project's released list.
func (r *Reconciler) release(ctx context.Context, p *v1alpha1.Project, app *v1beta1.Application) error {
	var released []v1alpha1.ObjectRef
	if raw := p.Annotations[tenancy.AnnotationReleased]; raw != "" {
		_ = json.Unmarshal([]byte(raw), &released)
	}
	seen := map[v1alpha1.ObjectRef]bool{}
	for _, ref := range released {
		seen[ref] = true
	}
	for _, ref := range app.Status.AppliedResources {
		if o := objectRef(ref); !seen[o] {
			seen[o] = true
			released = append(released, o)
		}
	}
	sort.Slice(released, func(i, j int) bool { return fmt.Sprint(released[i]) < fmt.Sprint(released[j]) })
	raw, _ := json.Marshal(released)
	patch := client.MergeFrom(p.DeepCopy())
	metav1.SetMetaDataAnnotation(&p.ObjectMeta, tenancy.AnnotationReleased, string(raw))
	if err := r.Client.Patch(ctx, p, patch); err != nil && !apierrors.IsNotFound(err) {
		return err
	}
	return nil
}

func objectRef(ref common.ClusterObjectReference) v1alpha1.ObjectRef {
	cluster := ref.Cluster
	if cluster == "" {
		cluster = "local"
	}
	return v1alpha1.ObjectRef{Cluster: cluster, APIVersion: ref.APIVersion, Kind: ref.Kind, Namespace: ref.Namespace, Name: ref.Name}
}

func labelsInclude(have, want map[string]string) bool {
	for k, v := range want {
		if have[k] != v {
			return false
		}
	}
	return true
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// inChain reports whether tenant is tenantOf or one of its ancestors.
func inChain(tenant, tenantOf string, st *loaded) bool {
	for _, t := range roles.Chain(tenantOf, st.tenants) {
		if t.Name == tenant {
			return true
		}
	}
	return false
}
