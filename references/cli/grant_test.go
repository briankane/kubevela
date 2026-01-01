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
package cli

import (
	"bytes"
	"context"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	serving "github.com/oam-dev/kubevela/pkg/apiserver/views"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

const (
	grantWeb, grantScaler = "vela:definitions:components:vela-system.webservice", "vela:definitions:traits:vela-system.scaler"
)

// grantHub answers GrantOptions as vela-core's API server does. before runs ahead of each write.
func grantHub(t *testing.T, before func(client.Client)) (client.Client, func(group string, args ...string) (string, string, error)) {
	t.Cleanup(func() { assumeYes = false })
	b := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Grants: []string{grantWeb}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}})
	for _, r := range roles.Desired(roles.Inputs{SystemNamespace: "vela-system", Config: roles.FreshInstall(), Definitions: []roles.Definition{
		{Kind: roles.DefinitionKinds[0], Namespace: "vela-system", Name: "webservice"}, {Kind: roles.DefinitionKinds[1], Namespace: "vela-system", Name: "scaler"}}}).Roles {
		b.WithObjects(r.DeepCopy())
	}
	c := interceptor.NewClient(b.Build(), interceptor.Funcs{
		Create: func(ctx context.Context, w client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			if r, ok := obj.(*authorizationv1.SubjectAccessReview); ok {
				r.Status.Allowed = true
				return nil
			}
			u, ok := obj.(*unstructured.Unstructured)
			if !ok || u.GetKind() != "GrantOptions" {
				return w.Create(ctx, obj, opts...)
			}
			in := &views.GrantOptions{}
			require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, in))
			allowed := interceptor.NewClient(w, interceptor.Funcs{Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
				obj.(*authorizationv1.SubjectAccessReview).Status.Allowed = true
				return nil
			}})
			got, err := (&serving.GrantFinder{Client: allowed}).Find(ctx, u.GetNamespace(), in, authenticationv1.UserInfo{Username: "ann"})
			if err != nil {
				return err
			}
			if before != nil {
				before(w)
			}
			u.Object, err = runtime.DefaultUnstructuredConverter.ToUnstructured(got)
			return err
		}})
	return c, velaOn(t, c)
}

// velaOn runs vela access and vela tenant as c.
func velaOn(t *testing.T, c client.Client) func(group string, args ...string) (string, string, error) {
	return func(group string, args ...string) (string, string, error) {
		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		streams := util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: errOut}
		f := velacmd.NewTestFactory(&rest.Config{}, c)
		cmd := map[string]func() *cobra.Command{"access": func() *cobra.Command { return AccessCommandGroup(f, "", streams) }, "tenant": func() *cobra.Command { return TenantCommandGroup(f, "", streams) },
			"project": func() *cobra.Command { return ProjectCommandGroup(f, common.Args{}, "", streams) }}[group]()
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(args)
		err := cmd.ExecuteContext(t.Context())
		return out.String(), errOut.String(), err
	}
}

func TestGrantingToATenantAndAProject(t *testing.T) {
	c, vela := grantHub(t, nil)
	_, said, err := vela("access", "grant", "trait/scaler", "--tenant", "payments")
	require.NoError(t, err)
	require.Equal(t, "trait/scaler granted to Tenant payments.\n", said)
	require.Equal(t, []string{grantWeb, grantScaler}, tenant(t, c, "payments").Spec.Grants)
	_, said, err = vela("access", "grant", "trait/scaler", "--tenant", "payments")
	require.NoError(t, err)
	require.Contains(t, said, "nothing to change")

	_, said, err = vela("access", "grant", "trait/scaler", "--project", "payments/api")
	require.NoError(t, err)
	require.Contains(t, said, "granted to project payments/api")
	_, said, err = vela("access", "revoke", "trait/scaler", "--project", "payments/api")
	require.NoError(t, err)
	require.Contains(t, said, "It still has trait/scaler, from")
	require.Contains(t, said, "payments")
	p := &v1alpha1.Project{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, p))
	require.Empty(t, p.Spec.Grants)

	out, _, err := vela("access", "grantable", "scaler", "--project", "payments/api")
	require.NoError(t, err)
	require.Regexp(t, `trait/scaler +from .*payments`, out)
	require.NotContains(t, out, "webservice")

	_, _, err = vela("access", "grant", "trait/scalar", "--tenant", "payments")
	require.ErrorContains(t, err, "there is no trait/scalar to grant here")
	for _, bad := range [][]string{{"grant", "trait/scaler"}, {"grant", "trait/scaler", "--tenant", "a", "--project", "a/b"}, {"grantable", "--project", "payments/api", "--limit"}} {
		_, _, err = vela("access", bad...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}

func TestAGrantIsNotLostToAnother(t *testing.T) {
	n := 0
	c, vela := grantHub(t, func(c client.Client) {
		if n++; n > 1 {
			return
		}
		x := tenant(t, c, "payments")
		x.Spec.Grants = append(x.Spec.Grants, "vela:clusters:all")
		require.NoError(t, c.Update(context.Background(), x))
	})
	_, _, err := vela("access", "grant", "trait/scaler", "--tenant", "payments")
	require.NoError(t, err)
	require.Equal(t, []string{grantWeb, "vela:clusters:all", grantScaler}, tenant(t, c, "payments").Spec.Grants, "what somebody wrote in between stays")
	require.Equal(t, 2, n)
}

func TestLimitingATenant(t *testing.T) {
	c, vela := grantHub(t, nil)
	_, _, err := vela("tenant", "limit", "add", "payments", "trait/scaler")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "the first limit takes things away, so a script says --yes")
	require.ErrorContains(t, err, "Limit Tenant payments to trait/scaler?")
	assumeYes = true
	_, _, err = vela("tenant", "limit", "add", "payments", "trait/scaler")
	require.NoError(t, err)
	require.Contains(t, tenant(t, c, "payments").Spec.Ceiling, grantScaler)
	assumeYes = false
	_, _, err = vela("tenant", "limit", "add", "payments", "component/webservice")
	require.NoError(t, err, "more is never less")
	_, _, err = vela("tenant", "limit", "remove", "payments", "component/webservice")
	require.NoError(t, err)
	require.NotContains(t, tenant(t, c, "payments").Spec.Ceiling, grantWeb)
	_, _, err = vela("tenant", "limit", "remove", "payments", "trait/scaler")
	require.ErrorContains(t, err, "leave nothing in the limit")
	assumeYes = true
	_, _, err = vela("tenant", "limit", "clear", "payments")
	require.NoError(t, err)
	require.Empty(t, tenant(t, c, "payments").Spec.Ceiling)
}

// memberHub is grantHub for somebody who belongs to project payments/api: they read their own project, and may ask the hub
// about no other's access, nor read a Tenant, a role or a binding.
func memberHub(t *testing.T, belongs bool) func(string, ...string) (string, string, error) {
	c, _ := grantHub(t, nil)
	no := func(what string) error { return apierrors.NewForbidden(schema.GroupResource{Resource: what}, "", nil) }
	return velaOn(t, interceptor.NewClient(c.(client.WithWatch), interceptor.Funcs{
		Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
			return no("objects")
		},
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return no("objects")
		},
		Create: func(ctx context.Context, w client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			u, ok := obj.(*unstructured.Unstructured)
			switch {
			case !ok, !belongs && u.GetKind() == "GrantOptions":
				return no("subjectaccessreviews")
			case u.GetKind() == "Membership":
				st := &views.MembershipStatus{}
				if belongs {
					st.Projects = []views.ProjectMembership{{Tenant: "payments", Name: "api", Namespace: "payments-api", Destinations: []string{"local/prod"}, Roles: []string{"developer"}, Assumes: []string{"admin"}}}
				}
				got, err := runtime.DefaultUnstructuredConverter.ToUnstructured(st)
				u.Object["status"] = got
				return err
			}
			return w.Create(ctx, obj, opts...)
		},
	}))
}

func TestAProjectsOwnPeopleMayAskWhatItMayUse(t *testing.T) {
	vela := memberHub(t, true)
	const web, scaler = "componentdefinitions/vela-system.webservice", "traitdefinitions/vela-system.scaler"
	for _, project := range []string{"payments/api", "payments-api"} {
		out, _, err := vela("access", "can-i", "use", web, "--project", project)
		require.NoError(t, err)
		require.Equal(t, "yes\n", out)
		out, _, err = vela("access", "can-i", "use", scaler, "--project", project)
		require.ErrorIs(t, err, ErrAccessRefused)
		require.Equal(t, "no: trait/scaler is not granted to project payments/api. An admin of Tenant payments grants it: vela access grant trait/scaler --project payments/api\n", out)
		out, _, err = vela("access", "why", "use", web, "--project", project)
		require.NoError(t, err)
		require.Regexp(t, `^yes: project payments/api has component/webservice, from .*payments\n$`, out)
		out, _, err = vela("access", "why", "use", "componentdefinitions/vela-system.none", "--project", project)
		require.NoError(t, err)
		require.Equal(t, "no: there is no componentdefinitions vela-system.none that project payments/api may be granted\n", out)
		out, _, err = vela("access", "list", "--project", project)
		require.NoError(t, err)
		require.Regexp(t, `(?s)definitions:\n  component/webservice, from .*payments`, out)
		require.Contains(t, out, "destinations now:\n  local/prod\n")
		require.Contains(t, out, "your roles:\n  developer; may assume admin\n")
		require.NotContains(t, out, "scaler")
	}
	out, _, err := vela("access", "can-i", "use", scaler, "--project", "payments/api", "--json")
	require.ErrorIs(t, err, ErrAccessRefused)
	require.Contains(t, out, `"allowed":false`)
	_, _, err = vela("access", "can-i", "operate", "virtualclusters/prod", "--project", "payments/api")
	require.NotErrorIs(t, err, ErrAccessRefused, "not knowing is not a no")
	require.ErrorContains(t, err, "only a hub admin may ask")
}

func TestAnotherProjectsAccessIsNotTold(t *testing.T) {
	vela := memberHub(t, false)
	for _, args := range [][]string{{"can-i", "use", "componentdefinitions/vela-system.webservice"}, {"why", "use", "componentdefinitions/vela-system.webservice"}, {"list"}} {
		out, _, err := vela("access", append(args, "--project", "payments-api")...)
		require.True(t, apierrors.IsForbidden(err), "%v: %v", args, err)
		require.NotErrorIs(t, err, ErrAccessRefused)
		require.Empty(t, out)
	}
}

func TestAProjectsListShowsAThingOnce(t *testing.T) {
	has := map[string]bool{"package/vela/http": true, "package/vela/kube": false}
	for name, want := range map[string]bool{
		"component/webservice": false, "category/database": true, "module/aws/v1": true, "definitions:standard": true,
		"package/vela/http": false, "package/vela/http:read": true, "function/vela/http.Get": true,
		"package/vela/kube:read": false, "function/vela/kube.Get": false, "operation/restart": false, "packages:read": false,
	} {
		require.Equal(t, want, listedAnyway(name, has), name)
	}
	has["packages"] = true
	for name, want := range map[string]bool{"packages": false, "packages:read": true, "package/vela/http": true, "function/vela/kube.Get": true} {
		require.Equal(t, want, listedAnyway(name, has), name)
	}
}

func TestAProjectsOwnPeopleMayUseAndSeeIt(t *testing.T) {
	t.Setenv("VELA_HOME", t.TempDir())
	vela := memberHub(t, true)
	for _, project := range []string{"payments/api", "payments-api"} {
		out, _, err := vela("project", "use", project)
		require.NoError(t, err)
		require.Equal(t, "Now using project payments/api (namespace payments-api).\n", out)
		out, _, err = vela("project", "show", project)
		require.NoError(t, err)
		require.Regexp(t, `(?s)Project +payments/api\n.*Namespace +payments-api\n.*May deploy to +local/prod\n`, out)
	}
	_, _, err := vela("project", "use", "payments/other")
	require.True(t, apierrors.IsForbidden(err), "%v", err)
}
