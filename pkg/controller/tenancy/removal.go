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
	"sort"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// decision is whether something that is being deleted is held, and why.
type decision struct {
	held            bool
	reason, message string
}

var released = decision{reason: tenancy.RemovalReleased}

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

func (r *Reconciler) decide(ctx context.Context, st *loaded, o client.Object, d decision) error {
	conditions := tenancy.RemovalConditions(o)
	was := append([]metav1.Condition{}, *conditions...)
	cond := metav1.Condition{Type: tenancy.ConditionRemovalHeld, Status: metav1.ConditionFalse, Reason: d.reason, Message: d.message, ObservedGeneration: o.GetGeneration()}
	if d.held {
		cond.Status = metav1.ConditionTrue
	}
	st.retry = st.retry || d.reason == tenancy.RemovalOperationRefused
	if meta.SetStatusCondition(conditions, cond); equality.Semantic.DeepEqual(was, *conditions) {
		return nil
	}
	return client.IgnoreNotFound(r.Client.Status().Update(ctx, o))
}

// tenantRemoval waits for the Tenants below t and for projects that somebody deleted by themselves, so that t's Operation
// finds all that is left as it was.
func (r *Reconciler) tenantRemoval(ctx context.Context, st *loaded, t *v1alpha1.Tenant) (decision, error) {
	if t.Name == tenancy.PlatformTenant() {
		return released, nil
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
		return removed, strings.Join(first, ", ")
	})
}

// projectRemoval lets a project go that its Tenant takes with it: the Tenant's Operation ran for it.
func (r *Reconciler) projectRemoval(ctx context.Context, st *loaded, p *v1alpha1.Project) (decision, error) {
	name := tenancy.ProjectTenant(p)
	if t := st.tenants[name]; name == tenancy.PlatformTenant() || t != nil && tenancy.Going(t) && p.Annotations[tenancy.AnnotationEndWith] != "" {
		return released, nil
	}
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: name, Name: p.Name}
	return r.removal(ctx, target, p, func() (*v2alpha1.OperationRemoved, string) {
		return describeRemoved(p.UID, tenancy.ProjectNamespace(p), roles.Chain(name, st.tenants), p), ""
	})
}

// removal is how the removal of o, which is target, stands with its Operation, which it starts if there is a template for
// one. describe says what goes with target, and what has to go before it.
func (r *Reconciler) removal(ctx context.Context, target v2alpha1.OperationTarget, o client.Object, describe func() (*v2alpha1.OperationRemoved, string)) (decision, error) {
	uid := o.GetUID()
	op := operation.NewRemoval("", target, v2alpha1.OperationRemoved{UID: uid})
	refused := func(err error) decision {
		return decision{held: true, reason: tenancy.RemovalOperationRefused, message: err.Error()}
	}
	switch err := r.Client.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
	case err != nil:
		return decision{}, err
	case op.Spec.Removal == nil || op.Spec.Removal.UID != uid:
		return refused(fmt.Errorf("Operation %s/%s has the name of the one that removes it, and is another: delete it", op.Namespace, op.Name)), nil
	default:
		if err := r.restart(ctx, o, op); err != nil {
			return decision{}, err
		}
		return standing(op), nil
	}
	tmpl, err := operation.FindRemoval(ctx, r.Client, v2alpha1.OperationAttachScope(target.Kind))
	if err != nil {
		return refused(err), nil
	}
	if tmpl == nil {
		return released, nil
	}
	removed, first := describe()
	if first != "" {
		return decision{held: true, reason: tenancy.RemovalWaitingForOthers, message: "waits for " + first + " to go first"}, nil
	}
	op = operation.NewRemoval(tmpl.Name, target, *removed)
	if err := r.Client.Create(ctx, op); err != nil && !apierrors.IsAlreadyExists(err) {
		return refused(fmt.Errorf("OperationTemplate %s holds the removal, and its Operation cannot be created: %w", tmpl.Name, err)), nil
	}
	return standing(op), nil
}

// restart has op, which holds the removal of o, run again for whoever asked that of o, from the step that failed. The mark
// comes off after op is asked: if that is cut short, the next pass finds op asked, or running, and only takes it off.
func (r *Reconciler) restart(ctx context.Context, o client.Object, op *v2alpha1.Operation) error {
	by := o.GetAnnotations()[tenancy.AnnotationRestartRemoval]
	if by == "" {
		return nil
	}
	if op.IsTerminal() && !letsGo(op) && op.Status.Request == nil {
		now := metav1.Now()
		raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": op.ResourceVersion},
			"status": map[string]interface{}{"request": v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: failedStep(op), By: by, Time: &now}}})
		if err != nil {
			return err
		}
		if err := r.Client.Status().Patch(ctx, op, client.RawPatch(types.MergePatchType, raw)); err != nil {
			return err
		}
	}
	raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"resourceVersion": o.GetResourceVersion(),
		"annotations": map[string]interface{}{tenancy.AnnotationRestartRemoval: nil}}})
	if err != nil {
		return err
	}
	return client.IgnoreNotFound(r.Client.Patch(ctx, o, client.RawPatch(types.MergePatchType, raw)))
}

// failedStep is the step op failed at, or "" to start over.
func failedStep(op *v2alpha1.Operation) string {
	for _, w := range op.Status.Workflows {
		for _, s := range w.Steps {
			if s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
				return s.Name
			}
		}
	}
	return ""
}

func letsGo(op *v2alpha1.Operation) bool { return op.LetsGo() || operation.Removing(op) }

// standing is what op, as it is, makes of the removal that waits for it. A Tenant's own admins read it, so it says nothing of
// what op holds.
func standing(op *v2alpha1.Operation) decision {
	name := op.Namespace + "/" + op.Name
	switch last := len(op.Status.Attempts) - 1; {
	case letsGo(op):
		return released
	case op.IsTerminal() && op.Status.Request != nil && op.Status.Request.Action == v2alpha1.OperationActionRestart:
		return decision{held: true, reason: tenancy.RemovalWaitingForOperation, message: "waits for Operation " + name + " to run again"}
	case op.IsTerminal() && last >= 0 && op.Status.Attempts[last].Action == v2alpha1.OperationActionRestart && op.Status.Attempts[last].Refused != "":
		return decision{held: true, reason: tenancy.RemovalRestartRefused, message: fmt.Sprintf("Operation %s did not succeed, and KubeVela could not restart it: a hub admin has to restart or skip it", name)}
	case op.IsTerminal():
		return decision{held: true, reason: tenancy.RemovalOperationFailed, message: fmt.Sprintf("Operation %s did not succeed: restart it, or skip it to go on without it", name)}
	}
	return decision{held: true, reason: tenancy.RemovalWaitingForOperation, message: "waits for Operation " + name}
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
