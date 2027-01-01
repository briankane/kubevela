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
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// reasonWaitingForApplications is the reason of a Project's Ready condition while it is removed and its Applications are
// still there.
const reasonWaitingForApplications = "WaitingForApplications"

// conditionRemovalHeld is on an Application that waits for an Operation before it is removed.
const conditionRemovalHeld condition.ConditionType = "RemovalHeld"

// namedApplications is how many of the Applications it waits for a Project names.
const namedApplications = 3

// endPolicy is what becomes of p, in Tenant t, when it is removed. t may be nil.
func endPolicy(p *v1alpha1.Project, t *v1alpha1.Tenant) v1alpha1.DeletionPolicy {
	if policy := p.Annotations[tenancy.AnnotationEndWith]; policy != "" {
		return v1alpha1.DeletionPolicy(policy)
	}
	if t == nil {
		return v1alpha1.DeletionPolicyRetain
	}
	return t.DeletionPolicyOrDefault()
}

// remainingApplications are those that go before anything else of p does: none where p is kept or has moved. A namespace
// that another Project holds is not p's, and the Platform's own is never emptied.
func remainingApplications(ctx context.Context, c client.Client, p *v1alpha1.Project, t *v1alpha1.Tenant) ([]v1beta1.Application, error) {
	if endPolicy(p, t) != v1alpha1.DeletionPolicyDelete || p.Annotations[tenancy.AnnotationMovedTo] != "" {
		return nil, nil
	}
	var out []v1beta1.Application
	for _, ns := range access.HubNamespaces(p) {
		if ns == tenancy.PlatformTenant() {
			continue
		}
		holder, err := access.HolderOf(ctx, c, ns)
		if err != nil {
			return nil, err
		}
		if holder == nil || holder.UID != p.UID {
			continue
		}
		var apps v1beta1.ApplicationList
		if err := c.List(ctx, &apps, client.InNamespace(ns)); err != nil {
			return nil, err
		}
		out = append(out, apps.Items...)
	}
	return out, nil
}

// goneFrom is the project being removed, by itself or with its Tenant, that app was in, or nil.
func goneFrom(ctx context.Context, c client.Client, app client.Object) (*v1alpha1.Project, error) {
	p, err := access.HolderOf(ctx, c, app.GetNamespace())
	if err != nil || p == nil || p.DeletionTimestamp != nil {
		return p, err
	}
	var t v1alpha1.Tenant
	if err := c.Get(ctx, client.ObjectKey{Name: tenancy.ProjectTenant(p)}, &t); err != nil || t.DeletionTimestamp == nil {
		return nil, client.IgnoreNotFound(err)
	}
	return p, nil
}

// goes passes on only that something has gone.
var goes = predicate.Funcs{
	CreateFunc:  func(event.CreateEvent) bool { return false },
	UpdateFunc:  func(event.UpdateEvent) bool { return false },
	GenericFunc: func(event.GenericEvent) bool { return false },
}

// waitsForApplications deletes the Applications of p, which is being removed, and reports whether any is still there,
// saying on p which.
func (r *Reconciler) waitsForApplications(ctx context.Context, p *v1alpha1.Project, t *v1alpha1.Tenant) (bool, error) {
	apps, err := remainingApplications(ctx, r.Client, p, t)
	if err != nil || len(apps) == 0 {
		return false, err
	}
	var says []string
	for i := range apps {
		app := &apps[i]
		if app.DeletionTimestamp == nil {
			if err := r.Client.Delete(ctx, app, client.Preconditions{UID: ptr.To(app.UID)}); client.IgnoreNotFound(err) != nil {
				return true, fmt.Errorf("removing Application %s/%s: %w", app.Namespace, app.Name, err)
			}
		}
		say := app.Namespace + "/" + app.Name
		if c := app.Status.GetCondition(conditionRemovalHeld); c.Status == corev1.ConditionTrue && c.Message != "" {
			say += " (" + c.Message + ")"
		}
		says = append(says, say)
	}
	slices.Sort(says)
	if n := len(says) - namedApplications; n > 0 {
		says = append(says[:namedApplications], fmt.Sprintf("%d more", n))
	}
	return true, r.sayWaiting(ctx, p, reasonWaitingForApplications, "waiting for its Applications to be removed: "+strings.Join(says, ", "))
}

// sayWaiting writes on p, which is being removed, what it waits for.
func (r *Reconciler) sayWaiting(ctx context.Context, p *v1alpha1.Project, reason, message string) error {
	was := p.Status.DeepCopy()
	meta.SetStatusCondition(&p.Status.Conditions, metav1.Condition{Type: "Ready", Status: metav1.ConditionFalse, Reason: reason, ObservedGeneration: p.Generation, Message: message})
	if equality.Semantic.DeepEqual(was, &p.Status) {
		return nil
	}
	return client.IgnoreNotFound(r.Client.Status().Update(ctx, p))
}

// heldForApplications are the projects of Tenant t that are being removed and still have Applications, by namespace. What
// planes made for one stays until they have gone, and with the Tenant going, what they made for all of it, under "".
func (r *Setup) heldForApplications(ctx context.Context, st *hubState, t *v1alpha1.Tenant) (map[string]bool, error) {
	out := map[string]bool{}
	for _, p := range st.projects {
		if tenancy.ProjectTenant(p) != t.Name || (p.DeletionTimestamp == nil && t.DeletionTimestamp == nil) {
			continue
		}
		apps, err := remainingApplications(ctx, r.Client, p, t)
		if err != nil {
			return nil, err
		}
		if len(apps) > 0 {
			out[tenancy.ProjectNamespace(p)] = true
			out[""] = out[""] || t.DeletionTimestamp != nil
		}
	}
	return out, nil
}
