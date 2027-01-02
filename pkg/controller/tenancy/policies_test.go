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
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// The API server fills in fields of a policy, so this needs a real one: a fake client keeps what was written.
func TestPoliciesInStepAreNotWritten(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	var writes []string
	base, err := client.NewWithWatch(e.cfg, client.Options{Scheme: e.scheme})
	require.NoError(t, err)
	r := &Reconciler{Exempt: e.r.Exempt, Client: interceptor.NewClient(base, interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			writes = append(writes, "create "+o.GetName())
			return c.Create(ctx, o, opts...)
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			writes = append(writes, "update "+o.GetName())
			return c.Update(ctx, o, opts...)
		},
	})}
	pass := func() []string {
		writes = nil
		require.NoError(t, r.ensurePolicies(ctx))
		return writes
	}
	pols, _ := tenancy.Policies(r.Exempt)
	require.Len(t, pass(), 2*len(pols), "the first pass writes each policy and its binding")
	require.Empty(t, pass(), "a pass with nothing to change")

	name := pols[0].Name
	policy := func() *admissionv1.ValidatingAdmissionPolicy {
		var p admissionv1.ValidatingAdmissionPolicy
		require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Name: name}, &p))
		return &p
	}
	binding := func() *admissionv1.ValidatingAdmissionPolicyBinding {
		var b admissionv1.ValidatingAdmissionPolicyBinding
		require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Name: name}, &b))
		return &b
	}
	for what, change := range map[string]func(p *admissionv1.ValidatingAdmissionPolicy){
		"rules": func(p *admissionv1.ValidatingAdmissionPolicy) {
			p.Spec.MatchConstraints.ResourceRules[0].Resources = []string{"nothing"}
		},
		"failure policy": func(p *admissionv1.ValidatingAdmissionPolicy) {
			ignore := admissionv1.Ignore
			p.Spec.FailurePolicy = &ignore
		},
		"namespace selector": func(p *admissionv1.ValidatingAdmissionPolicy) {
			p.Spec.MatchConstraints.NamespaceSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"a": "b"}}
		},
		"validations": func(p *admissionv1.ValidatingAdmissionPolicy) { p.Spec.Validations[0].Expression = "true" },
	} {
		was := policy()
		p := was.DeepCopy()
		change(p)
		require.NoError(t, e.admin.Update(ctx, p), what)
		require.Equal(t, []string{"update " + name}, pass(), what)
		require.Equal(t, was.Spec, policy().Spec, what)
	}

	was := binding()
	b := was.DeepCopy()
	b.Spec.ValidationActions = []admissionv1.ValidationAction{admissionv1.Audit}
	require.NoError(t, e.admin.Update(ctx, b))
	require.Equal(t, []string{"update " + name}, pass(), "a binding that no longer denies")
	require.Equal(t, was.Spec, binding().Spec)
	require.Empty(t, pass())
}

// A Secret can hold a token for a ServiceAccount that never expires, so nobody makes one for an account KubeVela acts as.
func TestNoStandingTokens(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}})
	e.reconcile()
	token := func(name, account string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: name,
			Annotations: map[string]string{corev1.ServiceAccountNameKey: account}}, Type: corev1.SecretTypeServiceAccountToken}
	}
	for _, account := range []string{"vela-role-breakglass", "vela-project", "vela-tenant"} {
		refused(t, account, "a token that never expires", func() error { return e.admin.Create(ctx, token("t", account)) })
	}
	mine := token("mine", "ci")
	require.NoError(t, e.admin.Create(ctx, mine), "an account of the project's own")
	mine.Annotations[corev1.ServiceAccountNameKey] = "vela-role-breakglass"
	require.Error(t, e.admin.Update(ctx, mine), "nor by turning one into it")
	require.NoError(t, e.admin.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "plain",
		Annotations: map[string]string{corev1.ServiceAccountNameKey: "vela-project"}}}), "a Secret of another type holds no token")
}

// How a Project ends is its Tenant's to say, and what a move left is recorded by the controller: a project's own admins may
// update the Project, and neither.
func TestAProjectsMarksAreTheControllers(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	lee := rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "lee"}
	ann := rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "ann"}
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: ann}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"},
			Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: lee, Role: v1alpha1.ProjectRoleAdmin}}}})
	e.reconcile()
	c := e.as("lee")
	change := func(f func(*v1alpha1.Project), opts ...client.UpdateOption) error {
		p := &v1alpha1.Project{}
		if err := c.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, p); err != nil {
			return err
		}
		if p.Annotations == nil {
			p.Annotations = map[string]string{}
		}
		f(p)
		return c.Update(ctx, p, opts...)
	}
	// Dry runs, since one let through before the API server has the policies would leave nothing for the next try to change.
	for key, value := range map[string]string{tenancy.AnnotationEndWith: "Delete", tenancy.AnnotationMovedTo: "elsewhere", tenancy.AnnotationReleased: "[]"} {
		refused(t, key, "KubeVela's to write", func() error {
			return change(func(p *v1alpha1.Project) { p.Annotations[key] = value }, client.DryRunAll)
		})
	}
	require.NoError(t, change(func(p *v1alpha1.Project) { p.Annotations["example.com/note"], p.Spec.Description = "mine", "ours" }))
	made := func(name string, notes map[string]string) error {
		return e.as("ann").Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: name, Annotations: notes}})
	}
	require.NoError(t, made("plain", nil), "a Tenant's own admin makes a project")
	require.NoError(t, made("noted", map[string]string{"example.com/note": "x"}))
	require.ErrorContains(t, made("marked", map[string]string{tenancy.AnnotationEndWith: "Delete"}), "KubeVela's to write")
}

// Which operations its projects run is a Tenant's admins' within its ceiling, and who runs and approves them the level above's.
func TestWhoSetsWhatOfOperations(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	ann := rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "ann"}
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: ann}}}})
	e.reconcile()
	change := func(c client.Client, f func(*v1alpha1.Tenant), opts ...client.UpdateOption) error {
		x := &v1alpha1.Tenant{}
		if err := c.Get(ctx, client.ObjectKey{Name: "payments"}, x); err != nil {
			return err
		}
		f(x)
		return c.Update(ctx, x, opts...)
	}
	approves := func(x *v1alpha1.Tenant) {
		x.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{v1alpha1.ProjectRoleAdmin: {ApproveImpact: []v1alpha1.OperationImpact{}}}
	}
	// A dry run, since one let through before the API server has the policies would leave nothing for the next try to change.
	refused(t, "its own admin says who approves", "only a hub admin", func() error { return change(e.as("ann"), approves, client.DryRunAll) })
	require.NoError(t, change(e.as("ann"), func(x *v1alpha1.Tenant) { x.Spec.Operations = []string{"vela:operations:module:postgres"} }))
	require.NoError(t, change(e.admin, approves))
	e.reconcile()
	x := &v1alpha1.Tenant{}
	require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, x))
	require.NotNil(t, x.Spec.ProjectRoles[v1alpha1.ProjectRoleAdmin].ApproveImpact, "an empty list is kept")
}

// A Tenant's admins write what its projects may use, so the roles they name are those that give use alone. Any other hands
// out what Kubernetes lets nobody bind who does not hold it, and takes somebody who may bind any role.
func TestWhichRolesATenantsAdminsGrant(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	user := func(name string) rbacv1.Subject {
		return rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: name}
	}
	// tess runs every Tenant and binds no roles: what she may not bind she may not grant either.
	e.create(&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "tenants-only"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"*"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"tenants", "projects"}}}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "tenants-only"}, RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "tenants-only"}, Subjects: []rbacv1.Subject{user("tess")}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: user("ann")}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}})
	e.reconcile()
	tenant := func(c client.Client, f func(*v1alpha1.TenantSpec), opts ...client.UpdateOption) error {
		x := &v1alpha1.Tenant{}
		if err := c.Get(ctx, client.ObjectKey{Name: "payments"}, x); err != nil {
			return err
		}
		f(&x.Spec)
		return c.Update(ctx, x, opts...)
	}
	project := func(c client.Client, f func(*v1alpha1.ProjectSpec), opts ...client.UpdateOption) error {
		x := &v1alpha1.Project{}
		if err := c.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, x); err != nil {
			return err
		}
		f(&x.Spec)
		return c.Update(ctx, x, opts...)
	}
	const no = "bind any ClusterRole"
	ann, tess := e.as("ann"), e.as("tess")
	// Dry runs, since one let through before the API server has the policies would leave nothing for the next try to change.
	for _, role := range []string{"cluster-admin", "admin", "vela:system", "vela:tenant:other:admin", "vela:clusters:prod:proxy", "vela:projects:other-web:read",
		"vela-tenant-admin", "x-vela:definitions:all", "vela:definitions"} {
		refused(t, "a Tenant's grant of "+role, no, func() error {
			return tenant(ann, func(s *v1alpha1.TenantSpec) { s.Grants = []string{"vela:definitions:standard", role} }, client.DryRunAll)
		})
		refused(t, "a Project's grant of "+role, no, func() error {
			return project(ann, func(s *v1alpha1.ProjectSpec) { s.Grants = []string{role} }, client.DryRunAll)
		})
	}
	refused(t, "a new Project's grant", no, func() error {
		return ann.Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "new"}, Spec: v1alpha1.ProjectSpec{Grants: []string{"cluster-admin"}}}, client.DryRunAll)
	})
	refused(t, "a grant by one who runs every Tenant", no, func() error {
		return tenant(tess, func(s *v1alpha1.TenantSpec) { s.Grants = []string{"cluster-admin"} }, client.DryRunAll)
	})
	refused(t, "a new Tenant's grant", no, func() error {
		return tess.Create(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "new"}, Spec: v1alpha1.TenantSpec{Grants: []string{"cluster-admin"}}}, client.DryRunAll)
	})
	refused(t, "a selector's grant", no, func() error {
		return tenant(tess, func(s *v1alpha1.TenantSpec) {
			s.SelectorGrants = []v1alpha1.SelectorGrant{{Namespaces: []string{"payments-api"}, Grants: []string{"cluster-admin"}}}
		}, client.DryRunAll)
	})

	made := []string{"vela:all", "vela:all:use", "vela:definitions:standard", "vela:definitions:components:vela-system.aws-rds", "vela:packages:all", "vela:operations:all", "vela:templates:all", "vela:planes:all"}
	require.NoError(t, tenant(ann, func(s *v1alpha1.TenantSpec) { s.Grants = made }))
	require.NoError(t, project(ann, func(s *v1alpha1.ProjectSpec) { s.Grants = made }))

	require.NoError(t, tenant(e.admin, func(s *v1alpha1.TenantSpec) { s.Grants = []string{"view"} }), "somebody who may bind it")
	require.NoError(t, tenant(ann, func(s *v1alpha1.TenantSpec) { s.Grants = []string{"view", "vela:packages:all"} }), "one already given stays through her changes")
	require.NoError(t, tenant(ann, func(s *v1alpha1.TenantSpec) { s.Grants = nil }), "and she may take it away")
	refused(t, "and not give it back", no, func() error {
		return tenant(ann, func(s *v1alpha1.TenantSpec) { s.Grants = []string{"view"} }, client.DryRunAll)
	})
}
