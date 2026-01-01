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
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// projectHub is a hub with Tenant payments, below acme, and its project web.
func projectHub(t *testing.T, objs ...client.Object) (client.Client, func(args ...string) (string, string, error)) {
	t.Setenv("VELA_HOME", t.TempDir())
	was := madeWait
	madeWait = time.Millisecond
	t.Cleanup(func() { madeWait, assumeYes = was, false })
	lead, err := tenancy.ParseSubject("group:leads")
	require.NoError(t, err)
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(objs,
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme", Admins: []v1alpha1.TenantAdmin{{Subject: lead}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "web", UID: "1"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-web", Phase: v1alpha1.NamespaceReady}})...).Build()
	return c, func(args ...string) (string, string, error) {
		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		cmd := ProjectCommandGroup(velacmd.NewTestFactory(&rest.Config{}, c), common.Args{}, "", util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: errOut})
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(args)
		err := cmd.ExecuteContext(t.Context())
		return out.String(), errOut.String(), err
	}
}

func project(t *testing.T, c client.Client, name string) *v1alpha1.Project {
	t.Helper()
	p := &v1alpha1.Project{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "vela-tenant-payments", Name: name}, p))
	return p
}

func TestProjectsAreMadeAndChanged(t *testing.T) {
	c, vela := projectHub(t)
	_, said, err := vela("create", "payments/shop", "--alias", "Web Shop", "--admin", "ann", "--admin", "group:shop-leads")
	require.NoError(t, err)
	require.Contains(t, said, "Project payments/shop is made")
	p := project(t, c, "shop")
	require.Equal(t, "Web Shop", p.Annotations[tenancy.AnnotationAlias])
	require.Len(t, p.Spec.Members, 2)
	require.Equal(t, v1alpha1.ProjectRoleAdmin, p.Spec.Members[1].Role)

	_, _, err = vela("create", "payments/shop")
	require.ErrorContains(t, err, "there is a project payments/shop already")
	for _, bad := range [][]string{{"create"}, {"create", "payments/Bad_Name"}, {"create", "payments/"}, {"create", "payments/x", "--admin", "group:"}, {"edit", "payments/web"}, {"show"}} {
		_, _, err = vela(bad...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}

	_, _, err = vela("edit", "payments/shop", "--description", "Sells things", "--alias", "")
	require.NoError(t, err)
	p = project(t, c, "shop")
	require.Equal(t, "Sells things", p.Spec.Description)
	require.NotContains(t, p.Annotations, tenancy.AnnotationAlias)
	_, _, err = vela("edit", "payments/none", "--alias", "x")
	require.ErrorContains(t, err, "there is no project payments/none")
}

func TestProjectsPeople(t *testing.T) {
	c, vela := projectHub(t)
	_, said, err := vela("members", "add", "payments/web", "ann", "group:oncall", "--role", "viewer", "--may-assume", "operator,developer")
	require.NoError(t, err)
	require.Equal(t, "ann, group:oncall added to project payments/web.\n", said)
	require.Len(t, project(t, c, "web").Spec.Members, 2)

	out, _, err := vela("members", "list", "payments/web", "-o", "json")
	require.NoError(t, err)
	var got []memberView
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, []memberView{
		{Subject: "user:ann", Role: "viewer", Assume: []v1alpha1.ProjectRole{"operator", "developer"}},
		{Subject: "group:oncall", Role: "viewer", Assume: []v1alpha1.ProjectRole{"operator", "developer"}},
		{Subject: "group:leads", Role: "admin", Tenant: "payments"},
	}, got)

	_, _, err = vela("members", "remove", "payments/web", "ann", "--role", "developer")
	require.NoError(t, err)
	require.Equal(t, []v1alpha1.ProjectRole{"operator"}, project(t, c, "web").Spec.Members[0].Assume)
	_, _, err = vela("members", "remove", "payments/web", "group:oncall", "group:leads")
	require.ErrorContains(t, err, "group:leads has no such role of project payments/web's own")
	require.Len(t, project(t, c, "web").Spec.Members, 2, "nobody is removed where one cannot be")

	for _, bad := range [][]string{{"add", "payments/web", "bob"}, {"add", "payments/web", "bob", "--role", "owner"}, {"add", "payments/web", "group:", "--role", "viewer"}} {
		_, _, err = vela(append([]string{"members"}, bad...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}

func TestDeletingAProjectSaysWhatGoes(t *testing.T) {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-web", Name: "shop"}}
	c, vela := projectHub(t, app)
	require.Equal(t, "Namespace payments-web and its 1 Application stay, in no project, until a hub admin adopts or releases the namespace.", whatGoes(context.Background(), c, project(t, c, "web")))
	tn := &v1alpha1.Tenant{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Name: "payments"}, tn))
	tn.Spec.DeletionPolicy = v1alpha1.DeletionPolicyDelete
	require.NoError(t, c.Update(context.Background(), tn))
	require.Equal(t, "Namespace payments-web and its 1 Application are deleted with it.", whatGoes(context.Background(), c, project(t, c, "web")))

	_, _, err := vela("delete", "payments/web")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "a script says --yes")
	project(t, c, "web")
	assumeYes = true
	_, _, err = vela("delete", "payments/web")
	require.NoError(t, err)
	require.True(t, apierrors.IsNotFound(c.Get(context.Background(), client.ObjectKey{Namespace: "vela-tenant-payments", Name: "web"}, &v1alpha1.Project{})))
}

func TestProjectsAreListedForAScript(t *testing.T) {
	_, vela := projectHub(t)
	out, _, err := vela("ls", "-o", "json")
	require.NoError(t, err)
	var got []projectView
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, "payments/web", got[0].Name)
	require.Equal(t, "payments-web", got[0].Namespace)
	out, _, err = vela("show", "payments/web")
	require.NoError(t, err)
	require.Contains(t, out, "payments-web")
}
