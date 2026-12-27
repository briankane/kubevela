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
package views_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestTheRolesThatWouldAllowIt(t *testing.T) {
	role := func(ns, name string, approval bool) client.Object {
		r := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: accessv1alpha1.AccessRoleSpec{MaxDuration: metav1.Duration{Duration: time.Hour}, RequireReason: true}}
		if approval {
			r.Spec.RequireApproval = &accessv1alpha1.Approval{Count: 1}
		}
		return r
	}
	objs := []client.Object{
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{Namespace: "payments-api"},
			Status: v1alpha1.ProjectStatus{Phase: v1alpha1.NamespaceReady, Namespace: "payments-api"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
		role("payments-api", "viewer", false), role("payments-api", "developer", false), role("payments-api", "secret", false),
		role("vela-tenant-payments", "oncall", false), role("vela-tenant-acme", "admin", true), role("vela-tenant-other", "admin", false), role("vela-system", "break-glass", true),
	}
	// may is what the API server allows: a person to assume, and a role's account to do.
	may := map[string]bool{}
	allow := func(user, ns, verb, resource string) {
		may[strings.Join([]string{user, ns, verb, resource}, " ")] = true
	}
	for _, r := range []string{"payments-api viewer", "payments-api developer", "vela-tenant-payments oncall", "vela-tenant-acme admin", "vela-tenant-other admin", "vela-system break-glass"} {
		ns, name, _ := strings.Cut(r, " ")
		allow("ann", ns, "assume", "roles/"+name)
		account := "system:serviceaccount:" + ns + ":vela-role-" + name
		if name != "viewer" {
			allow(account, "payments-api", "update", "applications/web")
		}
		if name != "viewer" && name != "oncall" {
			allow(account, "payments-api", "patch", "applications/status/web")
		}
		if ns == "vela-system" {
			allow(account, "", "create", "tenants/")
		}
	}
	allow("system:serviceaccount:payments-api:vela-role-secret", "payments-api", "update", "applications/web")
	asked := 0
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, w client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			r, ok := o.(*authorizationv1.SubjectAccessReview)
			require.True(t, ok, "nothing is written: %T", o)
			asked++
			a := r.Spec.ResourceAttributes
			res := a.Resource
			if a.Subresource != "" {
				res += "/" + a.Subresource
			}
			r.Status.Allowed = may[strings.Join([]string{r.Spec.User, a.Namespace, a.Verb, res + "/" + a.Name}, " ")]
			return nil
		}}).Build()
	find := func(user, ns string, needs ...api.RoleNeed) ([]string, error) {
		got, err := (&views.RoleFinder{Client: c}).Find(context.Background(), ns, &api.RoleOptions{Spec: api.RoleOptionsSpec{Needs: needs}}, authenticationv1.UserInfo{Username: user})
		if err != nil {
			return nil, err
		}
		var out []string
		for _, r := range got.Status.Roles {
			require.True(t, r.RequireReason)
			require.Equal(t, time.Hour, r.MaxDuration.Duration)
			s := r.Namespace + "/" + r.Name
			if r.RequireApproval {
				s += " (approval)"
			}
			out = append(out, s)
		}
		return out, nil
	}
	update := api.RoleNeed{Verb: "update", Group: "core.oam.dev", Resource: "applications", Name: "web"}
	status := api.RoleNeed{Verb: "patch", Group: "core.oam.dev", Resource: "applications", Subresource: "status", Name: "web"}

	got, err := find("ann", "payments-api", update)
	require.NoError(t, err)
	require.Equal(t, []string{"payments-api/developer", "vela-tenant-payments/oncall", "vela-tenant-acme/admin (approval)", "vela-system/break-glass (approval)"}, got,
		"the nearest first, and neither another Tenant's nor one she may not assume")
	got, err = find("ann", "payments-api", update, status)
	require.NoError(t, err)
	require.Equal(t, []string{"payments-api/developer", "vela-tenant-acme/admin (approval)", "vela-system/break-glass (approval)"}, got, "only those that allow all of it")
	got, err = find("ann", "vela-tenant-payments", api.RoleNeed{Verb: "create", Group: "core.oam.dev", Resource: "tenants", ClusterScoped: true})
	require.NoError(t, err)
	require.Equal(t, []string{"vela-system/break-glass (approval)"}, got)
	members := api.RoleNeed{Verb: "update", Group: "core.oam.dev", Resource: "projects", Name: "api"}
	allow("system:serviceaccount:payments-api:vela-role-developer", "vela-tenant-payments", "update", "projects/api")
	got, err = find("ann", "vela-tenant-payments", members)
	require.NoError(t, err)
	require.Equal(t, []string{"payments-api/developer"}, got, "a project's own role, for its Project")
	got, err = find("bob", "payments-api", update)
	require.NoError(t, err)
	require.Empty(t, got, "nothing is said of roles bob may not assume")

	asked = 0
	_, err = find("ann", "payments-api")
	require.ErrorContains(t, err, "spec.needs")
	_, err = find("ann", "payments-api", make([]api.RoleNeed, 21)...)
	require.ErrorContains(t, err, "at most 20")
	_, err = find("ann", "payments-api", api.RoleNeed{Verb: "get"})
	require.ErrorContains(t, err, "resource")
	require.Zero(t, asked)
}
