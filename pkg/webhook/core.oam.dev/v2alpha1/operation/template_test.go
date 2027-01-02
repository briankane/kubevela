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

package operation

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// TestMain sets the account the chart configures, without which a template must name one.
func TestMain(m *testing.M) {
	oamoperation.DefaultServiceAccount = "vela-operations"
	os.Exit(m.Run())
}

func step(name, typ string, sub ...string) oamv1alpha1.WorkflowStep {
	s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ}}
	for _, t := range sub {
		s.SubSteps = append(s.SubSteps, oamv1alpha1.WorkflowStepBase{Name: name + "-" + t, Type: t})
	}
	return s
}

func newTemplate(ns string, steps ...oamv1alpha1.WorkflowStep) *v2alpha1.OperationTemplate {
	return &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "backup"},
		Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication},
			Workflow: v2alpha1.OperationWorkflow{WorkflowSpec: oamv1alpha1.WorkflowSpec{Steps: steps}}}}
}

func templateRequest(t *testing.T, tmpl, old *v2alpha1.OperationTemplate) admission.Request {
	t.Helper()
	raw, err := json.Marshal(tmpl)
	require.NoError(t, err)
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Create, Namespace: tmpl.Namespace, Name: tmpl.Name,
		UserInfo: authnv1.UserInfo{Username: "ann"}, Object: runtime.RawExtension{Raw: raw}}}
	if old != nil {
		req.Operation = admissionv1.Update
		req.OldObject.Raw, err = json.Marshal(old)
		require.NoError(t, err)
	}
	return req
}

func stepDefinition(ns, name string, labels map[string]string) *v1beta1.WorkflowStepDefinition {
	return &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Labels: labels}}
}

// authorClient answers a SubjectAccessReview from may, as "<verb> <resource>/<name> in <namespace>".
func authorClient(t *testing.T, may map[string]bool, objs ...client.Object) client.Client {
	t.Helper()
	return reviewing(t, "ann", may, objs...)
}

// reviewing is a hub on which who, and nobody else, may do what may says.
func reviewing(t *testing.T, who string, may map[string]bool, objs ...client.Object) client.Client {
	t.Helper()
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, rbacv1.AddToScheme, authzv1.AddToScheme, v1alpha1.AddToScheme, v1beta1.AddToScheme, v2alpha1.AddToScheme} {
		require.NoError(t, add(s))
	}
	return fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			if r, ok := obj.(*authzv1.SubjectAccessReview); ok {
				a := r.Spec.ResourceAttributes
				r.Status.Allowed = r.Spec.User == who && may[a.Verb+" "+a.Resource+"/"+a.Name+" in "+a.Namespace]
				return nil
			}
			return c.Create(ctx, obj, opts...)
		}}).Build()
}

func TestATemplateIsCheckedAsItsAuthor(t *testing.T) {
	defs := []client.Object{
		stepDefinition("vela-system", "snapshot", nil), stepDefinition("vela-system", "wipe", nil), stepDefinition("team", "own", nil),
		stepDefinition("vela-system", "deploy", map[string]string{"scope": "Application"}),
		stepDefinition("vela-system", "write-status", map[string]string{"scope.oam.dev/operation": "true"}),
		stepDefinition("vela-system", "roll-clusters", map[string]string{"scope.oam.dev/cluster-rollout": "true"}),
		stepDefinition("vela-system", "either", map[string]string{"scope.oam.dev/application": "true", "scope.oam.dev/operation": "true"}),
	}
	may := map[string]bool{"get workflowstepdefinitions/snapshot in vela-system": true, "get workflowstepdefinitions/own in team": true,
		"get workflowstepdefinitions/deploy in vela-system": true, "get workflowstepdefinitions/write-status in vela-system": true,
		"get workflowstepdefinitions/either in vela-system": true}
	with := func(change func(*v2alpha1.OperationTemplate)) *v2alpha1.OperationTemplate {
		tmpl := newTemplate("team", step("a", "snapshot"))
		change(tmpl)
		return tmpl
	}
	for name, tc := range map[string]struct {
		tmpl    *v2alpha1.OperationTemplate
		refused string
	}{
		"steps the author may use, the hub's and their own": {tmpl: newTemplate("team", step("a", "snapshot"), step("b", "own"))},
		"built-in steps have no definition to check":        {tmpl: newTemplate("team", step("a", "suspend"), step("b", "step-group", "snapshot"))},
		"a step the author may not use":                     {tmpl: newTemplate("team", step("a", "snapshot"), step("b", "wipe")), refused: "spec.workflow.steps[1].type: Forbidden: ann may not use WorkflowStepDefinition wipe"},
		"nor in a sub-step":                                 {tmpl: newTemplate("team", step("a", "step-group", "snapshot", "wipe")), refused: "spec.workflow.steps[0].subSteps[1].type: Forbidden"},
		"a step that delivers Applications":                 {tmpl: newTemplate("team", step("a", "deploy")), refused: "WorkflowStepDefinition deploy does not run in Operations"},
		"a step that moves the clusters of a rollout":       {tmpl: newTemplate("team", step("a", "roll-clusters")), refused: "WorkflowStepDefinition roll-clusters does not run in Operations"},
		"a step for operations":                             {tmpl: newTemplate("team", step("a", "write-status"), step("b", "either"))},
		"a step with no definition":                         {tmpl: newTemplate("team", step("a", "coming-soon")), refused: `spec.workflow.steps[0].type: Not found: "coming-soon"`},
		"parameters that do not compile": {tmpl: with(func(o *v2alpha1.OperationTemplate) {
			o.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {a: strin}"}
		}), refused: "spec.parameters.cue: Invalid value: parameters.cue does not compile"},
		"a selector no label can match": {tmpl: with(func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Selector = &metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "a", Operator: "Near"}}}
		}), refused: "spec.attach.selector: Invalid value"},
		"nor one no cluster's can": {tmpl: with(func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "a", Operator: "Near"}}}
		}), refused: "spec.attach.clusterSelector: Invalid value"},
		"one run for the whole Application": {tmpl: with(func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.RunOnce = true })},
		"but not for one component": {tmpl: with(func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.RunOnce, o.Spec.Attach.Scope = true, ""
		}), refused: "spec.attach.runOnce: Forbidden: it is for scope Application"},
		"nor in chosen clusters": {tmpl: with(func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.RunOnce, o.Spec.Attach.ClusterSelector = true, &metav1.LabelSelector{}
		}), refused: "spec.attach.clusterSelector: Forbidden: a template with runOnce runs in the hub"},
		"an Application that leaves its component to the run": {tmpl: with(func(o *v2alpha1.OperationTemplate) {
			o.Spec.SuspendTargetReconciliation, o.Spec.Attach.Scope = true, ""
		})},
		"or itself": {tmpl: with(func(o *v2alpha1.OperationTemplate) { o.Spec.SuspendTargetReconciliation = true })},
		"but not where there is none": {tmpl: with(func(o *v2alpha1.OperationTemplate) {
			o.Spec.SuspendTargetReconciliation, o.Spec.Attach.Scope = true, v2alpha1.OperationAttachScopeNone
		}), refused: "spec.suspendTargetReconciliation: Forbidden: it is for scope Component or Application"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := (&TemplateValidator{Client: authorClient(t, may, defs...)}).Handle(context.Background(), templateRequest(t, tc.tmpl, nil))
			if tc.refused != "" {
				require.False(t, resp.Allowed)
				require.Contains(t, resp.Result.Message, tc.refused)
				return
			}
			require.True(t, resp.Allowed, resp.Result)
			require.Empty(t, resp.Warnings)
		})
	}

	t.Run("whoever changes the steps answers for them, whoever labels it does not", func(t *testing.T) {
		v := &TemplateValidator{Client: authorClient(t, nil, defs...)}
		old := newTemplate("team", step("a", "snapshot"))
		labelled := old.DeepCopy()
		labelled.Labels = map[string]string{"a": "b"}
		require.True(t, v.Handle(context.Background(), templateRequest(t, labelled, old)).Allowed)
		require.False(t, v.Handle(context.Background(), templateRequest(t, newTemplate("team", step("b", "snapshot")), old)).Allowed)
	})
}

func TestATemplatesRunAsIsCheckedAsItsAuthor(t *testing.T) {
	ask := func(t *testing.T, may map[string]bool, runAs *v2alpha1.OperationRunAs) admission.Response {
		tmpl := newTemplate("team", step("a", "suspend"))
		tmpl.Spec.RunAs = runAs
		return (&TemplateValidator{Client: authorClient(t, may)}).Handle(context.Background(), templateRequest(t, tmpl, nil))
	}
	named := &v2alpha1.OperationRunAs{ServiceAccountName: "backup"}
	t.Run("an account the author may use", func(t *testing.T) {
		require.True(t, ask(t, map[string]bool{"use serviceaccounts/backup in team": true}, named).Allowed)
	})
	t.Run("one they may only read, or use elsewhere", func(t *testing.T) {
		resp := ask(t, map[string]bool{"get serviceaccounts/backup in team": true, "use serviceaccounts/backup in vela-system": true}, named)
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "spec.runAs.serviceAccountName: Forbidden: ann may not use ServiceAccount team/backup")
	})
	t.Run("in a hub template as well", func(t *testing.T) {
		tmpl := newTemplate("vela-system", step("a", "suspend"))
		tmpl.Spec.RunAs = named
		ask := func(may map[string]bool) bool {
			return (&TemplateValidator{Client: authorClient(t, may)}).Handle(context.Background(), templateRequest(t, tmpl, nil)).Allowed
		}
		require.True(t, ask(map[string]bool{"use serviceaccounts/backup in vela-system": true}))
		require.False(t, ask(nil))
	})
	t.Run("more required than can be asked of the API server", func(t *testing.T) {
		many := make([]string, 11)
		for i := range many {
			many[i] = string(rune('a' + i))
		}
		resp := ask(t, nil, &v2alpha1.OperationRunAs{Requires: []v2alpha1.OperationAccess{{APIGroups: []string{""}, Resources: many, Verbs: many}}})
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "spec.runAs.requires: Invalid value: comes to 121 combinations")
	})
	invoker := &v2alpha1.OperationRunAs{Mode: v2alpha1.OperationRunAsInvoker}
	t.Run("the invoker, with the gate off", func(t *testing.T) {
		resp := ask(t, nil, invoker)
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "needs the AuthenticateOperation feature gate")
	})
	t.Run("the invoker, with it on", func(t *testing.T) {
		featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateOperation, true)
		require.True(t, ask(t, nil, invoker).Allowed)
	})
	t.Run("nobody, with no default configured", func(t *testing.T) {
		defer func(was string) { oamoperation.DefaultServiceAccount = was }(oamoperation.DefaultServiceAccount)
		oamoperation.DefaultServiceAccount = ""
		resp := ask(t, nil, nil)
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "--default-operation-service-account")
	})
}

func TestAProjectsTemplateIsCheckedAsTheProject(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	c := authorClient(t, map[string]bool{"get workflowstepdefinitions/snapshot in vela-system": true}, stepDefinition("vela-system", "snapshot", nil),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-prod"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "prod"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-prod", Phase: v1alpha1.NamespaceReady}})
	resp := (&TemplateValidator{Client: c}).Handle(context.Background(), templateRequest(t, newTemplate("payments-prod", step("a", "snapshot")), nil))
	require.False(t, resp.Allowed, "the author may, but the project it runs as holds no grant")
	require.Contains(t, resp.Result.Message, "may not use WorkflowStepDefinition vela-system/snapshot")
}

func TestAProjectsTemplateReadsOnlySourcesTheProjectMayUse(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	source := &v1beta1.SourceDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "routing"}}
	source.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `output: {region: "eu"}`}}
	c := authorClient(t, map[string]bool{"get sourcedefinitions/routing in vela-system": true}, source,
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-prod"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "prod"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-prod", Phase: v1alpha1.NamespaceReady}})
	tmpl := newTemplate("payments-prod", step("a", "suspend"))
	tmpl.Spec.Sources = []v2alpha1.OperationSource{{Name: "dr", Type: "routing"}}
	resp := (&TemplateValidator{Client: c}).Handle(context.Background(), templateRequest(t, tmpl, nil))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "may not use SourceDefinition vela-system/routing")
}

func TestAMigrationIsCheckedWhenItIsWritten(t *testing.T) {
	migration := func(name string) *v2alpha1.OperationTemplate {
		tmpl := newTemplate("vela-system", step("a", oamoperation.MigrateStepType))
		tmpl.Name = name
		tmpl.Spec.Attach = v2alpha1.OperationAttach{Hook: &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "aws/v1/bucket", To: "gcp/v1/bucket", Leftovers: v2alpha1.OperationLeftoversDelete}}}
		return tmpl
	}
	may := map[string]bool{"get workflowstepdefinitions/migrate-component in vela-system": true}
	ask := func(tmpl *v2alpha1.OperationTemplate, there ...client.Object) admission.Response {
		c := authorClient(t, may, append(there, stepDefinition("vela-system", oamoperation.MigrateStepType, nil))...)
		return (&TemplateValidator{Client: c}).Handle(context.Background(), templateRequest(t, tmpl, nil))
	}
	resp := ask(migration("up"))
	require.True(t, resp.Allowed, "%+v", resp.Result)
	unsaid := migration("up")
	unsaid.Spec.Attach.Migration().Leftovers = ""
	require.Contains(t, ask(unsaid).Result.Message, "spec.attach.hook.migrate.leftovers")
	require.Contains(t, ask(migration("again"), migration("up")).Result.Message, "OperationTemplate up migrates the same type to the same one")

	reads := migration("up")
	reads.Spec.Workflow.Steps[0].If = "$(context.migration.from == 'aws/v1/bucket')"
	resp = ask(reads)
	require.True(t, resp.Allowed, "%+v", resp.Result)
	reads.Spec.Workflow.Steps[0].If = "$(context.migration.part != '')"
	resp = ask(reads)
	require.True(t, resp.Allowed, "%+v", resp.Result)
	reads.Spec.Workflow.Steps[0].If = "$(context.migration.why == 'cost')"
	require.Contains(t, ask(reads).Result.Message, "why")
}

func TestALimitedProjectsTemplateIsNotToldOfAStep(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	c := authorClient(t, nil, stepDefinition("vela-system", "snapshot", nil),
		stepDefinition("vela-system", "deploy", map[string]string{"scope": "Application"}),
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Ceiling: []string{"vela:definitions:standard"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-prod"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "prod"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-prod", Phase: v1alpha1.NamespaceReady}})
	ask := func(steps ...oamv1alpha1.WorkflowStep) admission.Response {
		return (&TemplateValidator{Client: c}).Handle(context.Background(), templateRequest(t, newTemplate("payments-prod", steps...), nil))
	}
	access.AccessMode = access.ModeEnforce
	for name, steps := range map[string]func(string) []oamv1alpha1.WorkflowStep{
		"alone": func(typ string) []oamv1alpha1.WorkflowStep { return []oamv1alpha1.WorkflowStep{step("a", typ)} },
		"in a sub-step": func(typ string) []oamv1alpha1.WorkflowStep {
			return []oamv1alpha1.WorkflowStep{step("a", "step-group", typ)}
		},
		"pinned to version": func(typ string) []oamv1alpha1.WorkflowStep { return []oamv1alpha1.WorkflowStep{step("a", typ+"@v1")} },
	} {
		for _, hidden := range []string{"snapshot", "deploy"} {
			t.Run(hidden+" "+name, func(t *testing.T) {
				got, missing := ask(steps(hidden)...), ask(steps("nothing")...)
				require.False(t, got.Allowed)
				require.False(t, missing.Allowed, "admitting a missing step would tell it from a hidden one")
				require.Equal(t, strings.ReplaceAll(missing.Result.Message, "nothing", hidden), got.Result.Message)
				require.Empty(t, got.Warnings)
			})
		}
	}
	t.Run("built-in steps still need no definition", func(t *testing.T) {
		require.True(t, ask(step("a", "suspend")).Allowed)
	})
	t.Run("audit warns and admits", func(t *testing.T) {
		access.AccessMode = access.ModeAudit
		got := ask(step("a", "snapshot"))
		require.True(t, got.Allowed, got.Result)
		require.Len(t, got.Warnings, 1)
	})
}

func TestATemplateCarriesItsScopeAsALabel(t *testing.T) {
	labelled := func(scope v2alpha1.OperationAttachScope, label string) *v2alpha1.OperationTemplate {
		tmpl := newTemplate("team")
		tmpl.Spec.Attach.Scope = scope
		if label != "" {
			tmpl.Labels = map[string]string{v2alpha1.LabelOperationScope: label}
		}
		return tmpl
	}
	const component, application = v2alpha1.OperationAttachScopeComponent, v2alpha1.OperationAttachScopeApplication
	for name, tc := range map[string]struct {
		tmpl, old *v2alpha1.OperationTemplate
		patched   bool
		refused   bool
	}{
		"none written":                          {tmpl: labelled(application, ""), patched: true},
		"the right one written":                 {tmpl: labelled(application, "Application")},
		"another one written":                   {tmpl: labelled(application, "Component"), refused: true},
		"the scope changes and the label stays": {tmpl: labelled(application, "Component"), old: labelled(component, "Component"), patched: true},
		"the label is changed on its own":       {tmpl: labelled(component, "Application"), old: labelled(component, "Component"), refused: true},
		"the label is removed":                  {tmpl: labelled(component, ""), old: labelled(component, "Component"), patched: true},
	} {
		t.Run(name, func(t *testing.T) {
			resp := ScopeLabeller{}.Handle(context.Background(), templateRequest(t, tc.tmpl, tc.old))
			require.Equal(t, !tc.refused, resp.Allowed)
			require.Equal(t, tc.patched, len(resp.Patches) > 0)
		})
	}
}
