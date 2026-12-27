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

package access

import (
	"context"
	"reflect"
	"strings"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Roles writes what each AccessRole needs (KEP-2.37, Assumed roles): its ServiceAccount, vela-role-<name>, bound
// to the project role (or, in the system namespace, to the hub role's grants), and assume on it for assumableBy.
// It never mints tokens; vela-access-sessions does.
type Roles struct {
	Client          client.Client
	SystemNamespace string
}

// Reconcile implements reconcile.Reconciler.
func (r *Roles) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	var role accessv1alpha1.AccessRole
	if err := r.Client.Get(ctx, req.NamespacedName, &role); err != nil {
		if apierrors.IsNotFound(err) {
			return reconcile.Result{}, r.removeHubBindings(ctx, req.Namespace, req.Name, nil)
		}
		return reconcile.Result{}, err
	}
	if role.DeletionTimestamp != nil {
		return reconcile.Result{}, r.removeHubBindings(ctx, role.Namespace, role.Name, nil)
	}
	return reconcile.Result{}, r.write(ctx, &role)
}

func roleLabels(role *accessv1alpha1.AccessRole) map[string]string {
	return map[string]string{sessions.LabelManaged: "true", sessions.LabelRole: role.Namespace + "." + role.Name}
}

func (r *Roles) write(ctx context.Context, role *accessv1alpha1.AccessRole) error {
	lbl := roleLabels(role)
	account := sessions.RoleAccount(role.Name)
	sa := &corev1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: role.Namespace, Name: account}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, sa, func() error {
		sa.Labels = lbl
		return controllerutil.SetControllerReference(role, sa, r.Client.Scheme())
	}); err != nil {
		return err
	}
	subject := rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: role.Namespace, Name: account}

	var hub, local []string
	// A Tenant role, and tenant-admin, reach projects through the bindings the Tenant controller writes for them.
	_, inTenantNS := tenancy.TenantOfNamespace(role.Namespace)
	tenantRole := role.Spec.Role == tenancy.RoleTenantAdminName || (role.Namespace != r.SystemNamespace && inTenantNS)
	if tenantRole {
		rb := &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: role.Namespace, Name: account}}
		if err := r.Client.Delete(ctx, rb); client.IgnoreNotFound(err) != nil {
			return err
		}
	} else if role.Spec.Role != "" {
		if err := r.bind(ctx, role, account, rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole",
			Name: tenancy.ProjectRoleName(v1alpha1.ProjectRole(role.Spec.Role))}, []rbacv1.Subject{subject}); err != nil {
			return err
		}
	} else if role.Namespace == r.SystemNamespace {
		// A hub role reaches every project unless it says otherwise, so its grants are bound cluster-wide.
		for _, g := range role.Spec.Grants {
			name := "vela-role:" + role.Namespace + "." + role.Name + ":" + g
			if role.Spec.GrantScope == accessv1alpha1.GrantScopeNamespace {
				local = append(local, name)
				if err := r.bind(ctx, role, name, rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: g}, []rbacv1.Subject{subject}); err != nil {
					return err
				}
				continue
			}
			hub = append(hub, name)
			crb := &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: name}}
			if err := r.createOrUpdateCRB(ctx, crb, lbl, rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: g}, []rbacv1.Subject{subject}); err != nil {
				return err
			}
		}
	}
	if err := r.removeHubBindings(ctx, role.Namespace, role.Name, hub); err != nil {
		return err
	}
	if err := r.removeLocalGrants(ctx, role, local); err != nil {
		return err
	}

	// assume on this one role, for the people and groups it names.
	assume := "vela-assume-" + role.Name
	rl := &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: role.Namespace, Name: assume}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, rl, func() error {
		rl.Labels = lbl
		rl.Rules = []rbacv1.PolicyRule{{Verbs: []string{access.VerbAssume}, APIGroups: []string{"access.oam.dev"},
			Resources: []string{"roles"}, ResourceNames: []string{role.Name}}}
		return controllerutil.SetControllerReference(role, rl, r.Client.Scheme())
	}); err != nil {
		return err
	}
	if err := r.bind(ctx, role, assume, rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: assume}, role.Spec.AssumableBy); err != nil {
		return err
	}

	// approve and exempt on this one role, for its approvers and its exemption approvers.
	var approvers []rbacv1.Subject
	if role.Spec.RequireApproval != nil {
		approvers = role.Spec.RequireApproval.Approvers
	}
	if err := r.grantVerb(ctx, role, "vela-approve-"+role.Name, access.VerbApprove, approvers); err != nil {
		return err
	}
	return r.grantVerb(ctx, role, "vela-exempt-"+role.Name, access.VerbExempt, role.Spec.ExemptionApprovers)
}

// grantVerb gives subjects verb on the role through a Role and binding called name, or removes both with no subjects.
func (r *Roles) grantVerb(ctx context.Context, role *accessv1alpha1.AccessRole, name, verb string, subjects []rbacv1.Subject) error {
	if len(subjects) == 0 {
		for _, obj := range []client.Object{&rbacv1.RoleBinding{}, &rbacv1.Role{}} {
			obj.SetNamespace(role.Namespace)
			obj.SetName(name)
			if err := r.Client.Delete(ctx, obj); client.IgnoreNotFound(err) != nil {
				return err
			}
		}
		return nil
	}
	rl := &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: role.Namespace, Name: name}}
	if _, err := controllerutil.CreateOrUpdate(ctx, r.Client, rl, func() error {
		rl.Labels = roleLabels(role)
		rl.Rules = []rbacv1.PolicyRule{{Verbs: []string{verb}, APIGroups: []string{"access.oam.dev"},
			Resources: []string{"roles"}, ResourceNames: []string{role.Name}}}
		return controllerutil.SetControllerReference(role, rl, r.Client.Scheme())
	}); err != nil {
		return err
	}
	return r.bind(ctx, role, name, rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: name}, subjects)
}

func (r *Roles) bind(ctx context.Context, role *accessv1alpha1.AccessRole, name string, ref rbacv1.RoleRef, subjects []rbacv1.Subject) error {
	rb := &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: role.Namespace, Name: name}}
	if err := r.Client.Get(ctx, client.ObjectKeyFromObject(rb), rb); err == nil && rb.RoleRef != ref {
		if err := r.Client.Delete(ctx, rb); client.IgnoreNotFound(err) != nil {
			return err
		}
		rb = &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: role.Namespace, Name: name}}
	}
	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, rb, func() error {
		rb.Labels, rb.RoleRef, rb.Subjects = roleLabels(role), ref, subjects
		return controllerutil.SetControllerReference(role, rb, r.Client.Scheme())
	})
	return err
}

func (r *Roles) createOrUpdateCRB(ctx context.Context, crb *rbacv1.ClusterRoleBinding, lbl map[string]string, ref rbacv1.RoleRef, subjects []rbacv1.Subject) error {
	if err := r.Client.Get(ctx, client.ObjectKeyFromObject(crb), crb); err != nil {
		if !apierrors.IsNotFound(err) {
			return err
		}
		crb.Labels, crb.RoleRef, crb.Subjects = lbl, ref, subjects
		return r.Client.Create(ctx, crb)
	}
	if !reflect.DeepEqual(crb.Subjects, subjects) || !reflect.DeepEqual(crb.Labels, lbl) {
		crb.Labels, crb.Subjects = lbl, subjects
		return r.Client.Update(ctx, crb)
	}
	return nil
}

// removeHubBindings deletes a role's ClusterRoleBindings other than keep: cluster-scoped, they cannot be owned.
func (r *Roles) removeHubBindings(ctx context.Context, namespace, name string, keep []string) error {
	var crbs rbacv1.ClusterRoleBindingList
	if err := r.Client.List(ctx, &crbs, client.MatchingLabels{sessions.LabelRole: namespace + "." + name}); err != nil {
		return err
	}
	for i := range crbs.Items {
		if containsName(keep, crbs.Items[i].Name) {
			continue
		}
		if err := r.Client.Delete(ctx, &crbs.Items[i]); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return nil
}

// removeLocalGrants deletes the RoleBindings that hold a role's grants in its own namespace, other than keep.
func (r *Roles) removeLocalGrants(ctx context.Context, role *accessv1alpha1.AccessRole, keep []string) error {
	var rbs rbacv1.RoleBindingList
	if err := r.Client.List(ctx, &rbs, client.InNamespace(role.Namespace), client.MatchingLabels{sessions.LabelRole: role.Namespace + "." + role.Name}); err != nil {
		return err
	}
	for i := range rbs.Items {
		if !strings.HasPrefix(rbs.Items[i].Name, "vela-role:") || containsName(keep, rbs.Items[i].Name) {
			continue
		}
		if err := r.Client.Delete(ctx, &rbs.Items[i]); client.IgnoreNotFound(err) != nil {
			return err
		}
	}
	return nil
}

func containsName(names []string, n string) bool {
	for _, x := range names {
		if x == n {
			return true
		}
	}
	return false
}

// SetupWithManager watches AccessRoles and what they own.
func (r *Roles) SetupWithManager(mgr ctrl.Manager) error {
	byLabel := handler.EnqueueRequestsFromMapFunc(func(_ context.Context, o client.Object) []reconcile.Request {
		return roleRequest(o.GetLabels()[sessions.LabelRole])
	})
	return ctrl.NewControllerManagedBy(mgr).Named("vela-access-roles").
		For(&accessv1alpha1.AccessRole{}).
		Owns(&corev1.ServiceAccount{}).
		Owns(&rbacv1.RoleBinding{}).
		Owns(&rbacv1.Role{}).
		Watches(&rbacv1.ClusterRoleBinding{}, byLabel).
		Complete(r)
}

func roleRequest(v string) []reconcile.Request {
	// A namespace has no dots, so the first one ends it.
	for i := 0; i < len(v); i++ {
		if v[i] == '.' {
			return []reconcile.Request{{NamespacedName: client.ObjectKey{Namespace: v[:i], Name: v[i+1:]}}}
		}
	}
	return nil
}
