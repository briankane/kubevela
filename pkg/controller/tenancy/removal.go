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
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var released = operation.Hold{Reason: tenancy.RemovalReleased}

// decideRemovals says on each Tenant and Project that is being deleted whether an Operation holds it, and starts the
// Operation. What is let go is never held again, since some of it may be gone.
func (r *Reconciler) decideRemovals(ctx context.Context, st *loaded) error {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return nil
	}
	for _, name := range keys(st.tenants) {
		t := st.tenants[name]
		if t.DeletionTimestamp == nil || tenancy.Going(t) {
			continue
		}
		d, err := r.tenantRemoval(ctx, st, t)
		if err != nil {
			return err
		}
		if err := r.decide(ctx, st, t, d); err != nil {
			return err
		}
	}
	projects := append([]*v1alpha1.Project{}, st.leaving...)
	for _, name := range keys(st.projects) {
		projects = append(projects, st.projects[name])
	}
	for i, p := range projects {
		if p.DeletionTimestamp == nil || tenancy.Going(p) {
			continue
		}
		d := released
		if moved := i < len(st.leaving); !moved {
			var err error
			if d, err = r.projectRemoval(ctx, st, p); err != nil {
				return err
			}
		}
		if err := r.decide(ctx, st, p, d); err != nil {
			return err
		}
	}
	return nil
}

func (r *Reconciler) decide(ctx context.Context, st *loaded, o client.Object, d operation.Hold) error {
	conditions := tenancy.RemovalConditions(o)
	was := append([]metav1.Condition{}, *conditions...)
	cond := metav1.Condition{Type: tenancy.ConditionRemovalHeld, Status: metav1.ConditionFalse, Reason: d.Reason, Message: d.Message, ObservedGeneration: o.GetGeneration()}
	if d.Held {
		cond.Status = metav1.ConditionTrue
	}
	st.retry = st.retry || d.Reason == tenancy.RemovalOperationRefused
	if meta.SetStatusCondition(conditions, cond); equality.Semantic.DeepEqual(was, *conditions) {
		return nil
	}
	return client.IgnoreNotFound(r.Client.Status().Update(ctx, o))
}

// tenantRemoval waits for the Tenants below t and for projects that somebody deleted by themselves, so that t's Operation
// finds all that is left as it was.
func (r *Reconciler) tenantRemoval(ctx context.Context, st *loaded, t *v1alpha1.Tenant) (operation.Hold, error) {
	if t.Name == tenancy.PlatformTenant() {
		return released, nil
	}
	upgrades, err := r.endUpgrades(ctx, t)
	if err != nil {
		return released, err
	}
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: t.Name}
	return r.removal(ctx, target, t, func() (*v2alpha1.OperationRemoved, string) {
		var first []string
		for _, name := range keys(st.tenants) {
			if st.tenants[name].Spec.Parent == t.Name {
				first = append(first, "Tenant "+name)
			}
		}
		removed := describeRemoved(t.UID, tenantShared(t), roles.Chain(t.Name, st.tenants), nil)
		for _, name := range keys(st.projects) {
			p := st.projects[name]
			if tenancy.ProjectTenant(p) != t.Name {
				continue
			}
			if p.DeletionTimestamp != nil {
				first = append(first, "project "+p.Name)
			}
			removed.Projects = append(removed.Projects, describeProject(p))
		}
		sort.Slice(removed.Projects, func(i, j int) bool { return removed.Projects[i].Name < removed.Projects[j].Name })
		var waits []string
		if len(first) > 0 {
			waits = append(waits, strings.Join(first, ", ")+" to go first")
		}
		if len(upgrades) > 0 {
			waits = append(waits, strings.Join(upgrades, ", ")+" to end")
		}
		if len(waits) == 0 {
			return removed, ""
		}
		return removed, "waits for " + strings.Join(waits, " and ")
	})
}

// projectRemoval lets a project go that its Tenant takes with it: the Tenant's Operation ran for it.
func (r *Reconciler) projectRemoval(ctx context.Context, st *loaded, p *v1alpha1.Project) (operation.Hold, error) {
	name := tenancy.ProjectTenant(p)
	if t := st.tenants[name]; name == tenancy.PlatformTenant() || t != nil && tenancy.Going(t) && p.Annotations[tenancy.AnnotationEndWith] != "" {
		return released, nil
	}
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: name, Name: p.Name}
	return r.removal(ctx, target, p, func() (*v2alpha1.OperationRemoved, string) {
		return describeRemoved(p.UID, tenancy.ProjectNamespace(p), roles.Chain(name, st.tenants), p), ""
	})
}

// removal is how the removal of o, which is target, stands with its Operation. describe says what goes with target, and what
// has to go before it.
func (r *Reconciler) removal(ctx context.Context, target v2alpha1.OperationTarget, o client.Object, describe func() (*v2alpha1.OperationRemoved, string)) (operation.Hold, error) {
	return operation.HoldRemoval(ctx, r.Client, operation.Removal{Target: target, UID: o.GetUID(), By: operation.DeletedBy(o), Describe: describe,
		Asked: func(op *v2alpha1.Operation) error {
			return restart(ctx, r.Client, o, op, tenancy.AnnotationRestartRemoval)
		}})
}

// restart has op, which holds the removal or the upgrade of o, run again for whoever annotation on o says asked, from the step
// that failed. The mark comes off after op is asked: if that is cut short, the next pass finds op asked, or running, and only
// takes it off. Without an op it only comes off.
func restart(ctx context.Context, cli client.Client, o client.Object, op *v2alpha1.Operation, annotation string) error {
	by := o.GetAnnotations()[annotation]
	if by == "" {
		return nil
	}
	if op != nil && op.IsTerminal() && !operation.LetGo(op) && op.Status.Request == nil {
		now := metav1.Now()
		raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": op.ResourceVersion},
			"status": map[string]interface{}{"request": v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: operation.FailedStep(op), By: by, Time: &now}}})
		if err != nil {
			return err
		}
		if err := cli.Status().Patch(ctx, op, client.RawPatch(types.MergePatchType, raw)); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": o.GetResourceVersion(),
		"annotations": map[string]interface{}{annotation: nil}}})
	if err != nil {
		return err
	}
	return client.IgnoreNotFound(cli.Patch(ctx, o, client.RawPatch(types.MergePatchType, raw)))
}

// tenantShared is the namespace of t's shared objects.
func tenantShared(t *v1alpha1.Tenant) string {
	if t.Status.Namespace != "" {
		return t.Status.Namespace
	}
	return tenancy.TenantNamespace(t.Name)
}

func describeRemoved(uid types.UID, namespace string, chain []*v1alpha1.Tenant, p *v1alpha1.Project) *v2alpha1.OperationRemoved {
	info := tenancy.ChainInfo(chain, p)
	out := &v2alpha1.OperationRemoved{UID: uid, Namespace: namespace, TenantPath: info.Tenant.Path, TenantAttributes: info.Tenant.Attributes}
	if p != nil {
		out.Projects = []v2alpha1.OperationRemovedProject{describeProject(p)}
	}
	return out
}

func describeProject(p *v1alpha1.Project) v2alpha1.OperationRemovedProject {
	info := tenancy.ChainInfo([]*v1alpha1.Tenant{{}}, p).Project
	out := v2alpha1.OperationRemovedProject{Name: p.Name, Namespace: tenancy.ProjectNamespace(p), Attributes: info.Attributes, Environments: map[string]v2alpha1.OperationRemovedEnvironment{}}
	for name, e := range info.Environments {
		out.Environments[name] = v2alpha1.OperationRemovedEnvironment{Namespace: e.Namespace, Clusters: e.Clusters}
	}
	return out
}

// removes reports whether o is an Operation that removes a Tenant or a Project.
func removes(o client.Object) bool {
	op, ok := o.(*v2alpha1.Operation)
	return ok && op.Spec.Removal != nil
}
