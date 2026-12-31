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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/authentication/user"
	genericrequest "k8s.io/apiserver/pkg/endpoints/request"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
)

func TestOperationTemplatesAreThoseThePersonMayInvoke(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	ctx, c := context.Background(), hub()
	tmpl := func(ns, name string) *v2alpha1.OperationTemplate {
		return &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: v2alpha1.OperationTemplateSpec{
			Description: name + " here", Attach: v2alpha1.OperationAttach{AllowedComponentTypes: []string{"webservice"}},
			Parameters: &v2alpha1.OperationTemplateParameters{CUE: "parameter: {days: *30 | int, bucket: string}"}}}
	}
	for _, o := range []*v2alpha1.OperationTemplate{tmpl("vela-system", "backup"), tmpl("vela-system", "failover"), tmpl("payments-api", "restart"), tmpl("vela-system", "report")} {
		require.NoError(t, c.Create(ctx, o))
	}
	grant := func(ns, name string, to rbacv1.Subject, templates ...string) {
		require.NoError(t, c.Create(ctx, &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name}, Rules: []rbacv1.PolicyRule{{
			Verbs: []string{access.VerbInvoke}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"operationtemplates"}, ResourceNames: templates}}}))
		require.NoError(t, c.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
			RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: name}, Subjects: []rbacv1.Subject{to}}))
	}
	grant("payments-api", "niamh", rbacv1.Subject{Kind: rbacv1.UserKind, Name: "niamh"}, "vela-system.backup", "payments-api.restart")
	grant("payments-api", "oncall", rbacv1.Subject{Kind: rbacv1.GroupKind, Name: "oncall"}, "vela-system.failover")
	grant("payments-api", "project", rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: "payments-api", Name: access.ProjectServiceAccount}, "vela-system.failover")
	grant("plain", "elsewhere", rbacv1.Subject{Kind: rbacv1.UserKind, Name: "niamh"}, "vela-system.failover")

	grant("plain", "everyone", rbacv1.Subject{Kind: rbacv1.GroupKind, Name: access.DefaultGroup}, "vela-system.report")

	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	as := func(name string, groups ...string) context.Context {
		return genericrequest.WithUser(ctx, &user.DefaultInfo{Name: name, Groups: groups})
	}
	for name, tc := range map[string]struct {
		who  context.Context
		ns   string
		mode access.Mode
		want []string
	}{
		"what they were granted, and not what their project was": {who: as("niamh"), ns: "payments-api", mode: access.ModeEnforce, want: []string{"vela-system.backup", "payments-api.restart"}},
		"through a group too":          {who: as("niamh", "oncall"), ns: "payments-api", mode: access.ModeEnforce, want: []string{"vela-system.backup", "vela-system.failover", "payments-api.restart"}},
		"in that namespace only":       {who: as("niamh"), ns: "plain", mode: access.ModeEnforce, want: []string{"vela-system.failover", "vela-system.report"}},
		"off asks all the same":        {who: as("niamh"), ns: "payments-api", mode: access.ModeOff, want: []string{"vela-system.backup", "payments-api.restart"}},
		"nobody else sees any":         {who: as("declan"), ns: "payments-api", mode: access.ModeEnforce, want: []string{}},
		"what the hub grants everyone": {who: as("declan"), ns: "plain", mode: access.ModeEnforce, want: []string{"vela-system.report"}},
		"a retired namespace has none": {who: as("niamh"), ns: "payments-old", mode: access.ModeEnforce, want: []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			access.AccessMode = tc.mode
			got, err := v.OperationTemplates(tc.who, tc.ns)
			require.NoError(t, err)
			require.Equal(t, tc.want, names(got, func(o api.OperationTemplate) string { return o.Name }))
		})
	}

	got, err := v.OperationTemplates(as("niamh"), "payments-api")
	require.NoError(t, err)
	spec := got[0].Spec
	require.JSONEq(t, `{"allowedComponentTypes":["webservice"]}`, string(spec.Attach.Raw))
	spec.Attach = nil
	require.Equal(t, api.OperationTemplateSpec{Home: "vela-system", Name: "backup", Description: "backup here", Impact: "safe", Parameters: []api.OperationParameter{
		{Name: "days", Type: "int"}, {Name: "bucket", Type: "string", Required: true}}}, spec)

	// A crate's is called by its reference, and described in full by it.
	crates := tmpl("vela-system", "pg-v1-dump")
	crates.Labels = naming.IdentityLabels("pg", "v1", "dump")
	crates.Annotations = map[string]string{naming.AnnoFullNameKey: naming.FullName("pg", "v1", "dump")}
	require.NoError(t, c.Create(ctx, crates))
	grant("payments-api", "orla", rbacv1.Subject{Kind: rbacv1.UserKind, Name: "orla"}, "vela-system.pg-v1-dump")
	one, err := v.OperationTemplateNamed(as("orla"), "payments-api", "vela-system.pg-v1-dump")
	require.NoError(t, err)
	require.Equal(t, "pg/v1/dump", one.Spec.Name)
	require.NotNil(t, one.Spec.Schema)

	_, err = v.OperationTemplates(ctx, "payments-api")
	require.ErrorContains(t, err, "who makes it")
}

func TestOneOperationTemplateIsDescribedInFull(t *testing.T) {
	ctx, c, two := context.Background(), hub(), int32(2)
	is := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "failover"}, Spec: v2alpha1.OperationTemplateSpec{
		Approval: &v2alpha1.OperationApproval{Count: &two, Before: "promote"}, StartSuspended: true, SuspendTargetReconciliation: true, StartDelay: &metav1.Duration{Duration: 90 * time.Second},
		RunAs:      &v2alpha1.OperationRunAs{ServiceAccountName: "op-failover", Requires: []v2alpha1.OperationAccess{{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}}}},
		Parameters: &v2alpha1.OperationTemplateParameters{CUE: "parameter: {\n\t// +usage=Where to\n\tto: *\"eu\" | \"us\"\n}"},
		Workflow: v2alpha1.OperationWorkflow{Steps: []oamv1alpha1.WorkflowStep{
			{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "pause", Type: "dispatch-operations", Properties: &runtime.RawExtension{Raw: []byte(`{"token":"s3cret"}`)}}, ForEach: &oamv1alpha1.ForEach{}},
			{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "promote", Type: "step-group", If: "$(context.x)", DependsOn: []string{"pause"},
				Meta: &oamv1alpha1.WorkflowStepMeta{Alias: "Promote it", Description: "for good", Impact: oamv1alpha1.StepImpactIrreversible}},
				SubSteps: []oamv1alpha1.WorkflowStepBase{{Name: "one", Type: "job"}}},
		}}}}
	require.NoError(t, c.Create(ctx, is))
	require.NoError(t, c.Create(ctx, &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "backup"}}))
	require.NoError(t, c.Create(ctx, &rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Name: "niamh", Namespace: "payments-api"}, Rules: []rbacv1.PolicyRule{{
		Verbs: []string{access.VerbInvoke}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"operationtemplates"}, ResourceNames: []string{"vela-system.failover"}}}}))
	require.NoError(t, c.Create(ctx, &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "niamh", Namespace: "payments-api"},
		RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "niamh"}, Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, Name: "niamh"}}}))
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	ctx = genericrequest.WithUser(ctx, &user.DefaultInfo{Name: "niamh"})
	all, err := v.OperationTemplates(ctx, "payments-api")
	require.NoError(t, err)
	require.Len(t, all, 1)
	listed := all[0].Spec
	require.JSONEq(t, `{"count":2,"before":"promote"}`, string(listed.Approval.Raw))
	require.True(t, listed.StartSuspended)
	require.True(t, listed.SuspendTargetReconciliation)
	require.Equal(t, "1m30s", listed.StartDelay)
	require.Nil(t, listed.Schema)
	require.Nil(t, listed.RunAs)
	require.Empty(t, listed.Steps)

	got, err := v.OperationTemplateNamed(ctx, "payments-api", "vela-system.failover")
	require.NoError(t, err)
	require.Equal(t, "vela-system.failover", got.Name)
	require.JSONEq(t, `{"serviceAccountName":"op-failover","requires":[{"apiGroups":[""],"resources":["secrets"],"verbs":["get"]}]}`, string(got.Spec.RunAs.Raw))
	require.JSONEq(t, `{"type":"object","required":["to"],"properties":{"to":{"type":"string","title":"to","description":"Where to","default":"eu","enum":["eu","us"]}}}`, string(got.Spec.Schema.Raw))
	require.Equal(t, []api.OperationTemplateStep{
		{Name: "pause", Type: "dispatch-operations", Loop: true},
		{Name: "promote", Type: "step-group", Alias: "Promote it", Description: "for good", Impact: "irreversible", If: "$(context.x)", DependsOn: []string{"pause"}, Parallel: true,
			Steps: []api.OperationTemplateStep{{Name: "one", Type: "job"}}},
	}, got.Spec.Steps)

	_, err = v.OperationTemplateNamed(ctx, "payments-api", "vela-system.backup")
	require.True(t, apierrors.IsNotFound(err), "one they may not run is not there: %v", err)
}
