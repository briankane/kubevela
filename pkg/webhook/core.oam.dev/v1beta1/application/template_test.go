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

package application

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// templateHub is accessHub with a template that uses k8s-objects, which payments-api may not use itself.
func templateHub(t *testing.T) client.Client {
	t.Helper()
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTemplates, true)
	hub := accessHub(t)
	require.NoError(t, hub.Create(context.Background(), storeRevision()))
	return hub
}

func storeRevision() *v1alpha1.ApplicationTemplateRevision {
	return &v1alpha1.ApplicationTemplateRevision{
		ObjectMeta: metav1.ObjectMeta{Name: "store-v1.0.0", Namespace: "vela-system", Labels: map[string]string{oam.LabelTemplateName: "store"}},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: "1.0.0", Template: v1alpha1.ApplicationTemplateSpec{
			Requires: v1alpha1.TemplateRequires{Definitions: []v1alpha1.RequiredDefinition{{Kind: v1alpha1.DefinitionKindComponent, Name: "k8s-objects"}}},
			Files: map[string]string{"template.cue": `parameter: size: int
output: components: [{name: "a", type: "k8s-objects", properties: size: parameter.size}]`}}}}
}

func grantTemplate(t *testing.T, hub client.Client) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, hub.Create(ctx, &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "use-store"}, Rules: []rbacv1.PolicyRule{{
		Verbs: []string{access.VerbUse}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"applicationtemplates"}, ResourceNames: []string{access.QualifiedName("vela-system", "store")}}}}))
	var bindings rbacv1.ClusterRoleBindingList
	require.NoError(t, hub.List(ctx, &bindings))
	for _, b := range bindings.Items {
		if b.RoleRef.Name == roles.RoleDefinitionsStandard {
			require.NoError(t, hub.Create(ctx, &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "use-store"},
				RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "use-store"}, Subjects: b.Subjects}))
			return
		}
	}
	t.Fatal("no binding of the project's to copy")
}

func fromTemplate(version, parameters string) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "store", Namespace: "payments-api"}, Spec: v1beta1.ApplicationSpec{
		Template: &v1beta1.ApplicationTemplateRef{Name: "store", Version: version}, Parameters: &runtime.RawExtension{Raw: []byte(parameters)}}}
}

func TestTemplateShape(t *testing.T) {
	app := fromTemplate("1.0.0", `{}`)
	app.Spec.Policies = []v1beta1.AppPolicy{{Name: "where", Type: v1alpha1.TopologyPolicyType}}
	require.Empty(t, templateShape(app))
	app.Spec.Policies = append(app.Spec.Policies, v1beta1.AppPolicy{Name: "p", Type: "override"})
	app.Spec.Components = []common.ApplicationComponent{{Name: "a", Type: "k8s-objects"}}
	app.Spec.Sources = []v1beta1.ApplicationSource{{Name: "s"}}
	app.Spec.Workflow = &v1beta1.Workflow{}
	var at []string
	for _, e := range templateShape(app) {
		at = append(at, e.Field)
	}
	require.Equal(t, []string{"spec.components", "spec.sources", "spec.workflow", "spec.policies[1].type"}, at)
	for _, app := range []*v1beta1.Application{fromTemplate("1.0.0", `{}`), {}} {
		app.Spec.Triggers = []v1beta1.ApplicationTrigger{{Name: "ours"}}
		require.Empty(t, templateShape(app))
		app.Spec.Triggers[0].FromTemplate = true
		require.Equal(t, "spec.triggers[0].fromTemplate", templateShape(app)[0].Field)
	}
	app.Spec = v1beta1.ApplicationSpec{Parameters: &runtime.RawExtension{Raw: []byte(`{}`)}}
	require.Len(t, templateShape(app), 1, "parameters with no template")
}

func TestAProjectNeedsTheTemplateAndNotWhatIsInIt(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeEnforceWhereDefined)
	ctx, hub := context.Background(), templateHub(t)
	h := &ValidatingHandler{Client: hub}
	expand := func(app *v1beta1.Application) (*v1beta1.Application, string) {
		out, _, _, errs := h.expandTemplate(ctx, app, nil, admission.Request{})
		if len(errs) == 0 {
			return out, ""
		}
		return nil, errs.ToAggregate().Error()
	}
	require.NotEmpty(t, h.ValidateAccess(ctx, accessApp("payments-api", []string{"k8s-objects"}, nil)).Errs, "not on its own")

	_, before := expand(fromTemplate("1.0.0", `{"size":"wrong"}`))
	require.Contains(t, before, "may not use template store")
	require.NotContains(t, before, "size", "nothing of what is in it")
	_, absent := expand(fromTemplate("9.9.9", `{}`))
	require.Equal(t, before, absent, "nor whether it is there")

	tenant := &v1alpha1.Tenant{}
	require.NoError(t, hub.Get(ctx, client.ObjectKey{Name: "payments"}, tenant))
	tenant.Spec.Ceiling = []string{roles.RoleDefinitionsStandard}
	require.NoError(t, hub.Update(ctx, tenant))
	_, limited := expand(fromTemplate("1.0.0", `{"size":1}`))
	require.Contains(t, limited, "no template store 1.0.0 is published on this hub")

	tenant.Spec.Ceiling = nil
	require.NoError(t, hub.Update(ctx, tenant))
	grantTemplate(t, hub)
	app, msg := expand(fromTemplate("1.0.0", `{"size":1}`))
	require.Empty(t, msg)
	require.Equal(t, "k8s-objects", app.Spec.Components[0].Type)
	require.Empty(t, h.ValidateAccess(ctx, app).Errs)
	lost, err := WithdrawnAccess(ctx, hub, nil, app)
	require.NoError(t, err)
	require.Empty(t, lost)
	_, msg = expand(fromTemplate("1.0.0", `{"size":"wrong"}`))
	require.Contains(t, msg, "spec.parameters")

	require.NoError(t, hub.Delete(ctx, &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "use-store"}}))
	lost, err = WithdrawnAccess(ctx, hub, nil, app)
	require.NoError(t, err)
	require.Equal(t, []string{"template type store"}, lost)
}

// Whoever installs a template needs no access to what its triggers do, and does to what the ones they add do.
func TestTriggerPermissionsAreForTheTriggersAdded(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.ValidateDefinitionPermissions, true)
	app := fromTemplate("1.0.0", `{}`)
	app.Spec.Triggers = []v1beta1.ApplicationTrigger{
		{Name: "theirs", FromTemplate: true, Source: v1beta1.ApplicationTriggerSource{Type: "queue"}, Action: v1beta1.ApplicationTriggerAction{Type: "page"}},
		{Name: "ours", Source: v1beta1.ApplicationTriggerSource{Type: "queue"}, Action: v1beta1.ApplicationTriggerAction{Type: "deploy"}}}
	cli := interceptor.NewClient(fake.NewClientBuilder().WithScheme(utilcommon.Scheme).Build(), interceptor.Funcs{
		Create: func(context.Context, client.WithWatch, client.Object, ...client.CreateOption) error { return nil }}) // every review is refused
	errs := (&ValidatingHandler{Client: cli}).ValidateDefinitionPermissions(context.Background(), app, admission.Request{})
	require.Len(t, errs, 2)
	errs, _ = atWritten(app, append(errs, field.Invalid(field.NewPath("spec", "triggers").Index(0).Child("action"), "", "wrong")), nil)
	require.Equal(t, []string{"spec.triggers[0].action.type", "spec.triggers[0].source.type", "spec.template.triggers[0].action"}, []string{errs[0].Field, errs[1].Field, errs[2].Field})
}

func TestAnUnchangedInstallIsNotHeldToALostTemplate(t *testing.T) {
	ctx, h := context.Background(), &ValidatingHandler{Client: templateHub(t)}
	gone := fromTemplate("9.9.9", `{}`)
	relabelled := gone.DeepCopy()
	relabelled.Labels = map[string]string{"a": "b"}
	_, _, done, errs := h.expandTemplate(ctx, relabelled, gone, admission.Request{})
	require.True(t, done)
	require.Empty(t, errs)

	fixed := fromTemplate("1.0.0", `{"size":1}`)
	newer, older, done, errs := h.expandTemplate(ctx, fixed, gone, admission.Request{})
	require.False(t, done)
	require.Empty(t, errs)
	require.Len(t, newer.Spec.Components, 1)
	require.Empty(t, older.Spec.Components)
	require.Empty(t, fixed.Spec.Components, "the request itself is left alone")

	_, _, done, errs = h.expandTemplate(ctx, gone, fixed, admission.Request{})
	require.False(t, done)
	require.NotEmpty(t, errs, "a change to a version that is not there")
}

// Where a refusal points is counted as the author wrote the Application: what the template makes is under spec.template.
func TestRefusalsPointAtWhatIsWritten(t *testing.T) {
	app := fromTemplate("1.0.0", `{}`)
	app.Spec.Components = []common.ApplicationComponent{{Name: "web", Type: "webservice"}}
	app.Spec.Policies = []v1beta1.AppPolicy{{Name: "keep", Type: "garbage-collect"}, {Name: "where", Type: v1alpha1.TopologyPolicyType}}
	errs, warnings := atWritten(app, field.ErrorList{
		field.Invalid(field.NewPath("spec", "policies").Index(1).Child("properties"), "", "wrong"),
		field.Invalid(field.NewPath("spec", "policies").Index(0).Child("type"), "", "wrong"),
		field.Invalid(field.NewPath("spec", "components").Index(0), "", "wrong"),
		field.Invalid(field.NewPath("spec", "parameters"), "", "wrong"),
		field.Invalid(templatePath, "", "wrong"),
	}, []string{"spec.policies[1].type: old", "quota is near"})
	var at []string
	for _, e := range errs {
		at = append(at, e.Field)
	}
	require.Equal(t, []string{"spec.policies[0].properties", "spec.template.policies[0].type", "spec.template.components[0]",
		"spec.parameters", "spec.template"}, at)
	require.Equal(t, []string{"spec.policies[0].type: old", "quota is near"}, warnings)

	app.Spec.Template = nil
	errs, _ = atWritten(app, field.ErrorList{field.Invalid(field.NewPath("spec", "policies").Index(1), "", "wrong")}, nil)
	require.Equal(t, "spec.policies[1]", errs[0].Field)
}

func TestACreateIsRefusedWhereItIsWritten(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTemplates, true)
	rev := storeRevision()
	rev.Spec.Template.Requires.Definitions = append(rev.Spec.Template.Requires.Definitions, v1alpha1.RequiredDefinition{Kind: v1alpha1.DefinitionKindWorkflowStep, Name: "deploy"})
	rev.Spec.Template.Files["template.cue"] += `
output: workflow: steps: [{name: "go", type: "deploy", if: "` + strings.Repeat("[", 2000) + `"}]`
	h := &ValidatingHandler{Client: fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(rev).Build()}
	app := fromTemplate("1.0.0", `{"size":1}`)
	for _, old := range []*v1beta1.Application{nil, fromTemplate("0.9.0", `{}`)} {
		var errs field.ErrorList
		if old == nil {
			errs, _ = h.ValidateCreate(context.Background(), app, admission.Request{})
		} else {
			errs, _ = h.ValidateUpdate(context.Background(), app, old, admission.Request{})
		}
		require.Len(t, errs, 1)
		require.Equal(t, "spec.template.workflow.steps[0].if", errs[0].Field, errs[0].Detail)
	}
}
