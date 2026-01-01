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

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func tenantHub(t *testing.T, objs ...client.Object) (client.Client, func(args ...string) (string, string, error)) {
	was := madeWait
	madeWait = time.Millisecond
	t.Cleanup(func() { madeWait, assumeYes = was, false })
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(objs,
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "1"}, Status: v1alpha1.TenantStatus{Tenants: []string{"payments"}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments", UID: "2"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}, Status: v1alpha1.TenantStatus{Projects: []string{"api", "web"}}})...).Build()
	return c, func(args ...string) (string, string, error) {
		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		cmd := TenantCommandGroup(velacmd.NewTestFactory(&rest.Config{}, c), "", util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: errOut})
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(args)
		err := cmd.ExecuteContext(t.Context())
		return out.String(), errOut.String(), err
	}
}

func tenant(t *testing.T, c client.Client, name string) *v1alpha1.Tenant {
	t.Helper()
	got := &v1alpha1.Tenant{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Name: name}, got))
	return got
}

func TestTenantsAreMadeChangedAndShown(t *testing.T) {
	c, vela := tenantHub(t)
	_, _, err := vela("create", "cards", "--parent", "payments", "--alias", "Cards", "--admin", "group:cards-leads", "--admin-by-session", "ann")
	require.NoError(t, err)
	cards := tenant(t, c, "cards")
	require.Equal(t, "payments", cards.Spec.Parent)
	require.Equal(t, "Cards", cards.Annotations[tenancy.AnnotationAlias])
	require.Equal(t, []bool{false, true}, []bool{cards.Spec.Admins[0].Assume, cards.Spec.Admins[1].Assume})
	_, _, err = vela("create", "cards")
	require.ErrorContains(t, err, "there is a Tenant cards already")

	out, _, err := vela("list")
	require.NoError(t, err)
	require.Regexp(t, `(?s)acme .*\n└ payments .*api, web\n  └ cards .*Cards`, out)
	out, _, err = vela("ls", "-o", "json")
	require.NoError(t, err)
	var got []tenantView
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, []string{"payments"}, got[0].Tenants)

	_, _, err = vela("edit", "cards", "--standing-roles=false", "--when-deleted", "Delete", "--alias", "")
	require.NoError(t, err)
	cards = tenant(t, c, "cards")
	require.False(t, cards.StandingGrantsEnabled())
	require.Equal(t, v1alpha1.DeletionPolicyDelete, cards.Spec.DeletionPolicy)
	require.Empty(t, cards.Annotations[tenancy.AnnotationAlias])
	out, _, err = vela("show", "cards")
	require.NoError(t, err)
	require.Contains(t, out, "assumed for a session")
	require.Contains(t, out, "namespaces are deleted")

	for _, bad := range [][]string{{"create", "Bad"}, {"create", "x", "--admin", "group:"}, {"edit", "cards"}, {"edit", "cards", "--when-deleted", "Never"}, {"show"}} {
		_, _, err = vela(bad...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
	_, _, err = vela("show", "none")
	require.ErrorContains(t, err, "there is no Tenant none")
}

// A Tenant whose blueprint is not set up is not shown as ready, since its projects lack what the Platform gives them.
func TestATenantWithABrokenBlueprintIsNotReady(t *testing.T) {
	ready := metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Bound"}
	set := func(name string, status metav1.ConditionStatus, reason, message string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Status: v1alpha1.TenantStatus{Blueprint: &v1alpha1.BlueprintStatus{Name: "standard", Revision: "standard-v1.0.0"},
			Conditions: []metav1.Condition{ready, {Type: "BlueprintReady", Status: status, Reason: reason, Message: message}}}}
	}
	_, vela := tenantHub(t, set("broken", metav1.ConditionFalse, "PlaneUnhealthy", "plane quotas is not healthy in local/broken-web"), set("sound", metav1.ConditionTrue, "Healthy", ""))
	out, _, err := vela("show", "broken")
	require.NoError(t, err)
	require.Regexp(t, `Status +PlaneUnhealthy: plane quotas is not healthy in local/broken-web`, out)
	out, _, err = vela("show", "sound")
	require.NoError(t, err)
	require.Regexp(t, `Status +Ready\n`, out)
	out, _, err = vela("list")
	require.NoError(t, err)
	require.Regexp(t, `broken +- +PlaneUnhealthy`, out)
}

func TestATenantSaysWhatItWaitsFor(t *testing.T) {
	now := metav1.Now()
	held := func(name, of string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Status: v1alpha1.TenantStatus{Conditions: []metav1.Condition{
			{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Bound"}, {Type: of, Status: metav1.ConditionTrue, Reason: "WaitingForOperation", Message: "waits for Operation vela-system/" + name}}}}
	}
	going := held("going", tenancy.ConditionRemovalHeld)
	going.DeletionTimestamp, going.Finalizers = &now, []string{tenancy.Finalizer}
	_, vela := tenantHub(t, held("moving", tenancy.ConditionUpgradeHeld), going)
	out, _, err := vela("show", "moving")
	require.NoError(t, err)
	require.Regexp(t, `Status +Ready\n`, out)
	require.Regexp(t, `Upgrade +waits for Operation vela-system/moving`, out)
	out, _, err = vela("show", "going")
	require.NoError(t, err)
	require.Regexp(t, `Status +Deleting: waits for Operation vela-system/going`, out)
	require.NotContains(t, out, "Upgrade")
}

func TestANewTenantIsWaitedFor(t *testing.T) {
	c, vela := tenantHub(t)
	_, said, err := vela("create", "slow")
	require.NoError(t, err)
	require.Contains(t, said, "Tenant slow is made. It is not ready yet: vela tenant show slow says how it stands.")

	madeWait = 10 * time.Second
	settle := func(name string, cond metav1.Condition) {
		go func() {
			for t.Context().Err() == nil {
				x := &v1alpha1.Tenant{}
				if c.Get(context.Background(), client.ObjectKey{Name: name}, x) == nil {
					x.Status.Conditions = []metav1.Condition{cond}
					if c.Update(context.Background(), x) == nil {
						return
					}
				}
				time.Sleep(20 * time.Millisecond)
			}
		}()
	}
	settle("cards", metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue, Reason: "Bound"})
	_, said, err = vela("create", "cards")
	require.NoError(t, err)
	require.Contains(t, said, "Tenant cards is ready.")
	require.Equal(t, "Ready", viewTenant(tenant(t, c, "cards")).Status)

	settle("loans", metav1.Condition{Type: "Ready", Status: metav1.ConditionFalse, Reason: "CeilingViolated", Message: "outside its limit"})
	_, _, err = vela("create", "loans")
	require.ErrorContains(t, err, "made Tenant loans, which is not ready: outside its limit")
}

func TestATenantIsDeletedAfterThoseBelowIt(t *testing.T) {
	c, vela := tenantHub(t)
	assumeYes = true
	_, _, err := vela("delete", "acme")
	require.ErrorContains(t, err, "delete payments first")
	tenant(t, c, "acme")
	require.Equal(t, "Its projects go too: api, web. Their namespaces, and what runs in them, stay in no project until a hub admin adopts or releases them.", whatGoesWith(tenant(t, c, "payments")))
	assumeYes = false
	_, _, err = vela("delete", "payments")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "a script says --yes")
	assumeYes = true
	_, _, err = vela("delete", "payments")
	require.NoError(t, err)
	require.True(t, apierrors.IsNotFound(c.Get(context.Background(), client.ObjectKey{Name: "payments"}, &v1alpha1.Tenant{})))
}

func TestATenantIsNotKeptByOneAlreadyGone(t *testing.T) {
	c, vela := tenantHub(t)
	assumeYes = true
	require.NoError(t, c.Delete(context.Background(), tenant(t, c, "payments")))
	require.Equal(t, []string{"payments"}, tenant(t, c, "acme").Status.Tenants, "the status is a moment behind")
	_, _, err := vela("delete", "acme")
	require.NoError(t, err)
}

func TestTenantsPeople(t *testing.T) {
	c, vela := tenantHub(t)
	_, said, err := vela("members", "add", "payments", "group:oncall", "--role", "viewer", "--may-assume", "operator", "--admin", "ann", "--admin-by-session", "bob")
	require.NoError(t, err)
	require.Equal(t, "group:oncall, ann, bob added to Tenant payments.\n", said)
	out, _, err := vela("members", "ls", "payments", "-o", "json")
	require.NoError(t, err)
	var got []memberView
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.Equal(t, []memberView{{Subject: "user:ann", Role: "tenant-admin"}, {Subject: "user:bob", Assume: []v1alpha1.ProjectRole{"tenant-admin"}},
		{Subject: "group:oncall", Role: "viewer", Assume: []v1alpha1.ProjectRole{"operator"}}}, got)

	_, _, err = vela("members", "remove", "payments", "group:oncall", "--role", "tenant-admin")
	require.ErrorContains(t, err, "group:oncall has no such role")
	_, _, err = vela("members", "remove", "payments", "ann", "group:oncall")
	require.NoError(t, err)
	require.Len(t, tenant(t, c, "payments").Spec.Admins, 1)
	require.Empty(t, tenant(t, c, "payments").Spec.Members)
	for _, bad := range [][]string{{"payments"}, {"payments", "ann"}, {"payments", "--role", "viewer"}, {"payments", "ann", "--role", "owner"}} {
		_, _, err = vela(append([]string{"members", "add"}, bad...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}

func TestATenantFollowsABlueprint(t *testing.T) {
	plane := &v1alpha1.TenantPlaneRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "quotas-v1.0.0"},
		Spec: v1alpha1.TenantPlaneRevisionSpec{Version: "1.0.0", Plane: v1alpha1.TenantPlaneSpec{Parameter: `cpu: *"20" | string, pods: *10 | int, more: {a: *1 | int, b: *1 | int}`}}}
	revision := func(name, version string) *v1alpha1.TenantBlueprintRevision {
		return &v1alpha1.TenantBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: tenancy.RevisionName(name, version)},
			Spec: v1alpha1.TenantBlueprintRevisionSpec{Version: version, Blueprint: v1alpha1.TenantBlueprintSpec{Planes: []v1alpha1.BlueprintPlane{{Name: "quotas", Ref: v1alpha1.PlaneRef{Name: "quotas", Revision: "quotas-v1.0.0"}}}}}}
	}
	bare := &v1alpha1.TenantBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "bare-v1.0.0"}, Spec: v1alpha1.TenantBlueprintRevisionSpec{Version: "1.0.0"}}
	c, vela := tenantHub(t, plane, revision("standard", "1.0.0"), revision("standard", "1.1.0"), bare)
	values := func() string {
		if v := tenant(t, c, "payments").Spec.Values; v != nil {
			return string(v.Raw)
		}
		return ""
	}
	use := func(args ...string) error {
		_, _, err := vela(append([]string{"blueprint", "use", "payments"}, args...)...)
		return err
	}
	require.NoError(t, use("standard", "--version", "1.0.0", "--set", `quotas.cpu="50"`, "--set", "quotas.more.a=2"))
	require.Equal(t, &v1alpha1.BlueprintRef{Name: "standard", Revision: "standard-v1.0.0"}, tenant(t, c, "payments").Spec.BlueprintRef)
	require.JSONEq(t, `{"quotas":{"cpu":"50","more":{"a":2}}}`, values())
	require.NoError(t, use("--set", "quotas.more.b=3"))
	require.JSONEq(t, `{"quotas":{"cpu":"50","more":{"a":2,"b":3}}}`, values(), "one value more, and the same blueprint")
	require.Equal(t, "standard-v1.0.0", tenant(t, c, "payments").Spec.BlueprintRef.Revision)

	was := tenant(t, c, "payments")
	require.ErrorContains(t, use("--set", "quotas.cpu=50"), "plane quotas")
	require.ErrorContains(t, use("--set", "mesh.on=true"), "has no plane mesh")
	require.ErrorContains(t, use("none"), "no published revision")
	require.ErrorContains(t, use("bare"), "--reset-values drops the values it has now")
	require.Equal(t, was.ResourceVersion, tenant(t, c, "payments").ResourceVersion, "nothing refused is written")

	require.NoError(t, use("vela-system/bare", "--reset-values"))
	require.Empty(t, values())
	require.NoError(t, use("--inherit"))
	require.Nil(t, tenant(t, c, "payments").Spec.BlueprintRef)
	for _, bad := range [][]string{{}, {"--version", "1.0.0"}, {"standard", "--inherit"}, {"--set", "quotas=1"}, {"--set", "quotas.cpu"}} {
		require.Equal(t, ui.CodeUsage, ui.ExitCode(use(bad...)), "%v", bad)
	}
}

func TestSomebodyWhoMayNotListSeesWhatTheyBelongTo(t *testing.T) {
	served, empty := true, false
	c := interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).Build(), interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return apierrors.NewForbidden(tenants.GroupResource(), "", nil)
		},
		Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
			if !served {
				return apierrors.NewNotFound(tenants.GroupResource(), "")
			}
			u := obj.(*unstructured.Unstructured)
			require.Equal(t, "Membership", u.GetKind())
			s, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&views.MembershipStatus{
				Tenants:  []views.TenantMembership{{Name: "acme"}, {Name: "payments", Parent: "acme", Status: "Ready", Projects: []string{"api"}, Assumes: []string{"tenant-admin"}}},
				Projects: []views.ProjectMembership{{Tenant: "payments", Name: "api", Namespace: "payments-api", Status: "Ready", Roles: []string{"viewer"}, Assumes: []string{"admin"}}}})
			if !empty {
				u.Object["status"] = s
			}
			return err
		},
	})
	projectGroup := func(f velacmd.Factory, order string, streams util.IOStreams) *cobra.Command {
		return ProjectCommandGroup(f, common.Args{Schema: common.Scheme}, order, streams)
	}
	run := func(group func(velacmd.Factory, string, util.IOStreams) *cobra.Command, args ...string) (string, error) {
		out := &bytes.Buffer{}
		cmd := group(velacmd.NewTestFactory(&rest.Config{}, c), "", util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: &bytes.Buffer{}})
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(args)
		err := cmd.ExecuteContext(t.Context())
		return out.String(), err
	}
	out, err := run(TenantCommandGroup, "list")
	require.NoError(t, err)
	require.Regexp(t, `(?s)YOUR ROLES\nacme .*\n└ payments +- +Ready +api +may assume tenant-admin`, out)
	out, err = run(projectGroup, "ls")
	require.NoError(t, err)
	require.Regexp(t, `payments/api +payments-api +Ready +- +viewer; may assume admin`, out)
	out, err = run(projectGroup, "ls", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"name": "payments/api"`)

	empty = true
	out, err = run(projectGroup, "ls", "-o", "json")
	require.NoError(t, err)
	require.JSONEq(t, `[]`, out)
	served = false
	_, err = run(TenantCommandGroup, "list")
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.ErrorContains(t, err, "vela tenant show <tenant> shows one")
}
