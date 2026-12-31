/*
 Copyright 2026. The KubeVela Authors.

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
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	velacommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func removes(scope v2alpha1.OperationAttachScope) v2alpha1.OperationAttach {
	return v2alpha1.OperationAttach{Scope: scope, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
}

func removesAddon(addon string) v2alpha1.OperationAttach {
	attach := removes(v2alpha1.OperationAttachScopeAddon)
	attach.Hook.Remove.Addon = addon
	return attach
}

func addonRemoval(name, addon string) *v2alpha1.OperationTemplate {
	t := removalNamed(name, v2alpha1.OperationAttachScopeAddon)
	t.Spec.Attach = removesAddon(addon)
	return t
}

var (
	tenantAcme = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}
	addonKafka = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"}
)

func removalNamed(name string, scope v2alpha1.OperationAttachScope) *v2alpha1.OperationTemplate {
	t := templateIn("vela-system", name, plain("job"), plain(RemoveStepType))
	t.Spec.Attach, t.Spec.RunAs = removes(scope), &v2alpha1.OperationRunAs{ServiceAccountName: "offboarding"}
	return t
}

func TestWhatARemovalMaySay(t *testing.T) {
	for name, tc := range map[string]struct {
		change  func(*v2alpha1.OperationTemplate)
		refused string
	}{
		"of a Tenant":       {func(*v2alpha1.OperationTemplate) {}, ""},
		"of a Project":      {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeProject }, ""},
		"of an Application": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication }, ""},
		"of an Application, with no account": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Scope, o.Spec.RunAs = v2alpha1.OperationAttachScopeApplication, nil
		}, ""},
		"of an Application, dispatching once it is gone": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, plain(DispatchStepType))
		}, "spec.workflow.steps[2]: Forbidden: the Application, or all of it"},
		"of a cluster": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Scope, o.Spec.Attach.ClusterSelector = v2alpha1.OperationAttachScopeCluster, &metav1.LabelSelector{}
		}, ""},
		"of a cluster, with no account": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Scope, o.Spec.RunAs = v2alpha1.OperationAttachScopeCluster, nil
		}, "spec.runAs.serviceAccountName: Required"},
		"of a Tenant on some clusters": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.ClusterSelector = &metav1.LabelSelector{} },
			"spec.attach.clusterSelector: Forbidden"},
		"of any component": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeComponent },
			"spec.attach.allowedComponentTypes: Required"},
		"of nothing": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeNone },
			"attach.hook.remove is for scope Component, Application, Cluster, Tenant, Project or Addon"},
		"scope of a Tenant with no hook": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Hook, o.Spec.Workflow.Steps = nil, o.Spec.Workflow.Steps[:1]
		}, "give attach.hook.remove"},
		"of an addon": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach = removesAddon("kafka") }, ""},
		"of an addon it does not name": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach = removesAddon("") },
			"spec.attach.hook.remove.addon: Required"},
		"of a Tenant and an addon": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Hook.Remove.Addon = "kafka" },
			"spec.attach.hook.remove.addon: Forbidden: it is for scope Addon"},
		"with no account":     {func(o *v2alpha1.OperationTemplate) { o.Spec.RunAs = nil }, "spec.runAs.serviceAccountName: Required"},
		"outside vela-system": {func(o *v2alpha1.OperationTemplate) { o.Namespace = "team" }, "found in vela-system only"},
		"with nothing that removes": {func(o *v2alpha1.OperationTemplate) { o.Spec.Workflow.Steps = o.Spec.Workflow.Steps[:1] },
			"a removal needs a remove-target step"},
		"that removes twice": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, plain(RemoveStepType))
		}, "spec.workflow.steps[2]: Forbidden: it goes once"},
		"that migrates": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, plain(MigrateStepType))
		}, "migrate-component is for a template with attach.hook.migrate"},
	} {
		t.Run(name, func(t *testing.T) {
			tmpl := removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant)
			tc.change(tmpl)
			errs := CheckHook(tmpl)
			if tc.refused == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			require.Contains(t, errs[0].Error(), tc.refused)
		})
	}
	stray := templateIn("vela-system", "backup", plain(RemoveStepType))
	require.Contains(t, CheckHook(stray).ToAggregate().Error(), "remove-target is for a template with attach.hook.remove")
	dispatches := removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant)
	dispatches.Spec.Workflow.Steps = append(dispatches.Spec.Workflow.Steps, plain(DispatchStepType))
	require.ErrorContains(t, CheckDispatches(&dispatches.Spec), "a removal or an upgrade is of no component")
}

func TestTheTemplateOfARemoval(t *testing.T) {
	ctx := context.Background()
	tenant, project := removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant), removalNamed("bye", v2alpha1.OperationAttachScopeProject)
	theirs := removalNamed("mine", v2alpha1.OperationAttachScopeTenant)
	theirs.Namespace = "team"
	hub := func(objs ...client.Object) client.Client {
		return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()
	}
	c := hub(tenant, project, theirs, migrationNamed("up", "a", "b"))
	got, err := FindRemoval(ctx, c, tenantAcme)
	require.NoError(t, err)
	require.Equal(t, "vela-system/goodbye", got.Namespace+"/"+got.Name)
	got, err = FindRemoval(ctx, c, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"})
	require.NoError(t, err)
	require.Equal(t, "bye", got.Name)
	got, err = FindRemoval(ctx, hub(project), tenantAcme)
	require.NoError(t, err)
	require.Nil(t, got)

	again := removalNamed("again", v2alpha1.OperationAttachScopeTenant)
	other, err := RemovesAlso(ctx, c, again)
	require.NoError(t, err)
	require.Equal(t, "goodbye", other)
	other, err = RemovesAlso(ctx, c, tenant)
	require.NoError(t, err)
	require.Empty(t, other)
	_, err = FindRemoval(ctx, hub(tenant, again), tenantAcme)
	require.ErrorContains(t, err, "removal of a Tenant: again, goodbye")
}

func TestTheOperationOfARemoval(t *testing.T) {
	tenant := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}
	name := func(target v2alpha1.OperationTarget, uid string) string {
		return NewRemoval("goodbye", target, v2alpha1.OperationRemoved{UID: types.UID(uid)}).Name
	}
	require.Regexp(t, "^remove-acme-[0-9a-f]+$", name(tenant, "1"))
	require.Equal(t, name(tenant, "1"), name(tenant, "1"))
	require.NotEqual(t, name(tenant, "1"), name(tenant, "2"), "one made again under the name")
	require.Regexp(t, "^remove-acme-api-[0-9a-f]+$", name(v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}, "3"))

	op := NewRemoval("goodbye", tenant, v2alpha1.OperationRemoved{UID: "1"})
	require.Equal(t, "vela-system", op.Namespace)
	require.Equal(t, []string{"local"}, op.Spec.Clusters)
	require.True(t, op.Hooked())
	require.False(t, Removing(op))
	at := func(typ string, phase workflowv1alpha1.WorkflowStepPhase) {
		op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
			StepStatus: workflowv1alpha1.StepStatus{ID: "s", Type: typ, Phase: phase}}}}}}
	}
	at("job", workflowv1alpha1.WorkflowStepPhaseRunning)
	require.False(t, Removing(op))
	at(RemoveStepType, workflowv1alpha1.WorkflowStepPhasePending)
	require.False(t, Removing(op))
	at(RemoveStepType, workflowv1alpha1.WorkflowStepPhaseRunning)
	require.True(t, Removing(op))
	op.Status.Phase = v2alpha1.OperationPhaseCancelled
	require.False(t, Removing(op))
}

func TestWhatTheStepsOfARemovalRead(t *testing.T) {
	removed := v2alpha1.OperationRemoved{UID: "1", Namespace: "acme-api", TenantPath: []string{"root", "acme"}, TenantAttributes: map[string]string{"tier": "gold"},
		Projects: []v2alpha1.OperationRemovedProject{{Name: "api", Namespace: "acme-api", Environments: map[string]v2alpha1.OperationRemovedEnvironment{"prod": {Namespace: "acme-prod", Clusters: []string{"eu"}}}}}}
	project := NewRemoval("bye", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}, removed)
	info := ChangedInfo(project)
	require.Equal(t, tenancyctx.Tenant{Name: "acme", Path: []string{"root", "acme"}, Attributes: map[string]string{"tier": "gold"}}, info.Tenant)
	require.Equal(t, tenancyctx.Project{Name: "api", Attributes: map[string]string{}, Environments: map[string]tenancyctx.Environment{"prod": {Namespace: "acme-prod", Clusters: []string{"eu"}}}}, info.Project)
	tenant := NewRemoval("goodbye", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, removed)
	require.Empty(t, ChangedInfo(tenant).Project.Name, "which project would it be")

	got := RemovalContext(project.Spec.Target, &removed)
	require.Equal(t, map[string]interface{}{"namespace": "acme-api", "projects": []interface{}{map[string]interface{}{"name": "api", "namespace": "acme-api",
		"attributes": map[string]interface{}{}, "environments": map[string]interface{}{"prod": map[string]interface{}{"namespace": "acme-prod", "clusters": []interface{}{"eu"}}}}}}, got)

	reads := func(tmpl *v2alpha1.OperationTemplate) bool {
		_, ok := StepContext(&tmpl.Spec).FieldValue(velaprocess.ContextRemoval)
		return ok
	}
	require.True(t, reads(removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant)))
	require.False(t, reads(templateIn("vela-system", "backup", plain("job"))))
}

func TestAnAddonsRemovalIsItsOwn(t *testing.T) {
	ctx := context.Background()
	drain, empty := addonRemoval("drain", "kafka"), addonRemoval("empty", "redis")
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(drain, empty, removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant)).Build()
	got, err := FindRemoval(ctx, c, addonKafka)
	require.NoError(t, err)
	require.Equal(t, "drain", got.Name)
	got, err = FindRemoval(ctx, c, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "nats"})
	require.NoError(t, err)
	require.Nil(t, got)

	other, err := RemovesAlso(ctx, c, addonRemoval("again", "kafka"))
	require.NoError(t, err)
	require.Equal(t, "drain", other)
	other, err = RemovesAlso(ctx, c, addonRemoval("again", "nats"))
	require.NoError(t, err)
	require.Empty(t, other)

	require.True(t, Removes(&drain.Spec.Attach, addonKafka))
	require.False(t, Removes(&empty.Spec.Attach, addonKafka))
	tenants := removes(v2alpha1.OperationAttachScopeTenant)
	require.False(t, Removes(&tenants, addonKafka))
	require.True(t, Removes(&tenants, tenantAcme))
	require.Equal(t, "addon kafka", RemovalOf(&drain.Spec.Attach))
	require.Equal(t, "a Tenant", RemovalOf(&tenants))

	require.NotEqual(t, NewRemoval("x", *addonKafka, v2alpha1.OperationRemoved{UID: "1"}).Name,
		NewRemoval("x", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "kafka"}, v2alpha1.OperationRemoved{UID: "1"}).Name)
}

func TestWhichApplicationIsAnAddon(t *testing.T) {
	app := func(namespace, name, addon string) *v1beta1.Application {
		a := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
		if addon != "" {
			a.Labels = map[string]string{"addons.oam.dev/name": addon}
		}
		return a
	}
	require.Equal(t, addonKafka, AddonTarget(app("vela-system", "addon-kafka", "kafka")))
	require.Nil(t, AddonTarget(app("vela-system", "addon-kafka", "")), "anybody may call theirs that")
	require.Nil(t, AddonTarget(app("shop", "addon-kafka", "kafka")))
	require.Nil(t, AddonTarget(app("vela-system", "mine", "kafka")))
}

func TestTheTargetIsReadWhereItIs(t *testing.T) {
	ctx := context.Background()
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka", UID: "a"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "t"}},
		&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "eu", UID: "c"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "api", UID: "p"}},
	).Build()
	project := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}
	for uid, target := range map[types.UID]*v2alpha1.OperationTarget{"a": addonKafka, "t": tenantAcme, "p": project, "c": {Kind: v2alpha1.OperationTargetCluster, Name: "eu"}} {
		live, err := ReadTarget(ctx, c, "vela-system", target, uid)
		require.NoError(t, err)
		require.NotNil(t, live, target.Kind)
		live, err = ReadTarget(ctx, c, "vela-system", target, "older")
		require.NoError(t, err)
		require.Nil(t, live, "another of the name")
	}
	live, err := ReadTarget(ctx, c, "vela-system", &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "redis"}, "a")
	require.NoError(t, err)
	require.Nil(t, live)
	require.Equal(t, "applications", TargetResource(addonKafka).Resource)
	require.Equal(t, "spokeclusters", TargetResource(&v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}).Resource)
}

func TestWhatTheStepsOfAnAddonsRemovalRead(t *testing.T) {
	op := NewRemoval("drain", *addonKafka, v2alpha1.OperationRemoved{UID: "1", Namespace: "vela-system", Addon: &v2alpha1.OperationRemovedAddon{Version: "1.2.0", Clusters: []string{"eu", "local"}}})
	require.Equal(t, map[string]interface{}{"namespace": "vela-system", "addon": "kafka", "version": "1.2.0", "clusters": []interface{}{"eu", "local"}}, RemovalContext(op.Spec.Target, op.Spec.Removal))
	require.Empty(t, ChangedInfo(op).Tenant.Name)
	bare := RemovalContext(op.Spec.Target, &v2alpha1.OperationRemoved{Addon: &v2alpha1.OperationRemovedAddon{}})
	require.Equal(t, []interface{}{}, bare["clusters"], "a step need not ask whether it is there")

	schema, ok := StepContext(&addonRemoval("drain", "kafka").Spec).FieldValue(velaprocess.ContextRemoval)
	require.True(t, ok)
	require.NoError(t, schema.Unify(schema.Context().Encode(bare)).Err())
	require.Error(t, schema.Unify(schema.Context().Encode(RemovalContext(tenantAcme, &v2alpha1.OperationRemoved{}))).Err(), "it has no projects")
}

// shop is an Application of a database and a web server in namespace, deleted by somebody.
func shop(namespace string) *v1beta1.Application {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "shop", UID: "1", Labels: map[string]string{"tier": "production"}}}
	app.Spec.Components = []velacommon.ApplicationComponent{{Name: "db", Type: "postgres"}, {Name: "web", Type: "webservice"}}
	return app
}

func applicationRemoval(name string, change func(*v2alpha1.OperationAttach)) *v2alpha1.OperationTemplate {
	t := removalNamed(name, v2alpha1.OperationAttachScopeApplication)
	t.Spec.RunAs = nil
	if change != nil {
		change(&t.Spec.Attach)
	}
	return t
}

func TestWhichTemplateIsForAnApplicationsRemoval(t *testing.T) {
	ctx := context.Background()
	tier := func(is string) func(*v2alpha1.OperationAttach) {
		return func(a *v2alpha1.OperationAttach) {
			a.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{"tier": is}}
		}
	}
	databases := func(a *v2alpha1.OperationAttach) { a.RequiredComponentTypes = []string{"postgres"} }
	mine := applicationRemoval("mine", nil)
	mine.Namespace = "team"
	ordinary := applicationRemoval("ordinary", nil)
	ordinary.Spec.Attach.Hook = nil
	for name, tc := range map[string]struct {
		templates []client.Object
		namespace string
		want, err string
	}{
		"none":                           {},
		"one for every Application":      {templates: []client.Object{applicationRemoval("all", nil)}, want: "all"},
		"the one that matches":           {templates: []client.Object{applicationRemoval("prod", tier("production")), applicationRemoval("dev", tier("dev"))}, want: "prod"},
		"one for what it is made of":     {templates: []client.Object{applicationRemoval("backup", databases)}, want: "backup"},
		"one that is no hook":            {templates: []client.Object{ordinary}},
		"one that is not the platform's": {templates: []client.Object{mine}},
		"one for other things":           {templates: []client.Object{removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant), addonRemoval("drain", "shop")}},
		"two": {templates: []client.Object{applicationRemoval("prod", tier("production")), applicationRemoval("backup", databases)},
			err: "more than one OperationTemplate in vela-system is for the removal of Application shop: backup, prod"},
		"the platform's own": {templates: []client.Object{applicationRemoval("all", nil)}, namespace: "vela-system"},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.namespace == "" {
				tc.namespace = "team"
			}
			c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(tc.templates...).Build()
			got, err := FindApplicationRemoval(ctx, c, shop(tc.namespace))
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			if tc.want == "" {
				require.Nil(t, got)
				return
			}
			require.Equal(t, tc.want, got.Name)
		})
	}
	all, prod := applicationRemoval("all", nil), applicationRemoval("prod", tier("production"))
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(all, prod).Build()
	for tmpl, want := range map[*v2alpha1.OperationTemplate]string{all: "", prod: "", applicationRemoval("each", nil): "all"} {
		also, err := RemovesAnyAlso(ctx, c, tmpl)
		require.NoError(t, err)
		require.Equal(t, want, also, tmpl.Name)
		also, err = RemovesAlso(ctx, c, tmpl)
		require.NoError(t, err)
		require.Empty(t, also, "two may match only some Applications")
	}
}

func TestTheOperationOfAnApplicationsRemoval(t *testing.T) {
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}
	op := NewRemoval("backup", target, v2alpha1.OperationRemoved{UID: "1", Namespace: "team", Application: &v2alpha1.OperationRemovedApplication{
		Components: []v2alpha1.OperationRemovedComponent{{Name: "db", Type: "postgres"}}, Clusters: []string{"local", "prod-eu"}}})
	require.Equal(t, "team", op.Namespace, "where its people see it")
	require.Empty(t, op.OwnerReferences, "Kubernetes would delete it with the Application")
	require.Equal(t, []string{"local"}, op.Spec.Clusters)
	require.Equal(t, client.ObjectKey{Namespace: "team", Name: "shop"}, TargetKey(op.Namespace, op.Spec.Target))
	read := RemovalContext(op.Spec.Target, op.Spec.Removal)
	require.Equal(t, map[string]interface{}{"namespace": "team", "clusters": []interface{}{"local", "prod-eu"},
		"components": []interface{}{map[string]interface{}{"name": "db", "type": "postgres"}}}, read)
	schema := cuecontext.New().CompileString(RemovalContextSchema(v2alpha1.OperationAttachScopeApplication))
	require.NoError(t, schema.Unify(schema.Context().Encode(read)).Validate(cue.Concrete(true)))
	in, err := ClustersOfChange(context.Background(), nil, op)
	require.NoError(t, err)
	require.Equal(t, []string{"local", "prod-eu"}, in)

	require.False(t, Outlives(op))
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
		StepStatus: workflowv1alpha1.StepStatus{Type: RemoveStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}
	require.True(t, Outlives(op))
}

func TestWhatAnApplicationWaitsForBeforeItsRemoval(t *testing.T) {
	op := func(name string, change func(*v2alpha1.Operation)) client.Object {
		o := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name}}
		o.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}
		o.Status.Phase = v2alpha1.OperationPhaseRunning
		if change != nil {
			change(o)
		}
		return o
	}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(op("restore", nil),
		op("failover", func(o *v2alpha1.Operation) {
			o.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}
			o.Status.Phase = v2alpha1.OperationPhaseSuspended
		}),
		op("over", func(o *v2alpha1.Operation) { o.Status.Phase = v2alpha1.OperationPhaseFailed }),
		op("elsewhere", func(o *v2alpha1.Operation) { o.Spec.Target.Application = "store" }),
		op("of-none", func(o *v2alpha1.Operation) { o.Spec.Target = nil }),
		op("part-of-restore", func(o *v2alpha1.Operation) { o.Labels = map[string]string{v2alpha1.LabelOperationParent: "restore"} }),
		op("remove-shop", func(o *v2alpha1.Operation) { o.Spec.Removal = &v2alpha1.OperationRemoved{UID: "1", Namespace: "team"} }),
	).Build()
	running, err := RunningOn(context.Background(), c, shop("team"))
	require.NoError(t, err)
	var names []string
	for _, o := range running {
		names = append(names, o.Name)
	}
	require.Equal(t, []string{"failover", "restore"}, names)
}

func clusterRemoval(name string, labels map[string]string) *v2alpha1.OperationTemplate {
	t := removalNamed(name, v2alpha1.OperationAttachScopeCluster)
	if labels != nil {
		t.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchLabels: labels}
	}
	return t
}

func TestWhichTemplateIsForAClustersRemoval(t *testing.T) {
	ctx := context.Background()
	prod, eu := map[string]string{"env": "prod"}, map[string]string{"region": "eu"}
	ordinary := clusterRemoval("ordinary", nil)
	ordinary.Spec.Attach.Hook = nil
	broken := clusterRemoval("broken", map[string]string{"not a label": "x"})
	for name, tc := range map[string]struct {
		templates []client.Object
		want, err string
	}{
		"none":                  {},
		"one for every cluster": {templates: []client.Object{clusterRemoval("all", nil)}, want: "all"},
		"the one that matches":  {templates: []client.Object{clusterRemoval("prod", prod), clusterRemoval("dev", map[string]string{"env": "dev"})}, want: "prod"},
		"one that is no hook":   {templates: []client.Object{ordinary}},
		"one for other things":  {templates: []client.Object{removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant), applicationRemoval("backup", nil)}},
		"two": {templates: []client.Object{clusterRemoval("prod", prod), clusterRemoval("eu", eu)},
			err: "more than one OperationTemplate in vela-system is for the removal of cluster eu-1: eu, prod"},
		"one that cannot be read": {templates: []client.Object{broken}, err: "OperationTemplate broken: invalid clusterSelector"},
	} {
		t.Run(name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(tc.templates...).Build()
			got, err := FindClusterRemoval(ctx, c, &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: "eu-1", Labels: map[string]string{"env": "prod", "region": "eu"}}})
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			if tc.want == "" {
				require.Nil(t, got)
				return
			}
			require.Equal(t, tc.want, got.Name)
		})
	}
	all, some := clusterRemoval("all", nil), clusterRemoval("prod", prod)
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(all, some, applicationRemoval("backup", nil)).Build()
	for tmpl, want := range map[*v2alpha1.OperationTemplate]string{all: "", some: "", clusterRemoval("each", nil): "all"} {
		also, err := RemovesAnyAlso(ctx, c, tmpl)
		require.NoError(t, err)
		require.Equal(t, want, also, tmpl.Name)
		also, err = RemovesAlso(ctx, c, tmpl)
		require.NoError(t, err)
		require.Empty(t, also, "two may match only some clusters")
	}
}

func TestTheOperationOfAClustersRemoval(t *testing.T) {
	removed := v2alpha1.OperationRemoved{UID: "1", Namespace: "infra", Cluster: &v2alpha1.OperationRemovedCluster{Destroyed: true}}
	op := NewRemoval("export", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}, removed)
	require.Equal(t, "infra", op.Namespace, "its own people may see it there")
	require.Equal(t, []string{"eu"}, op.Spec.Clusters)
	require.Regexp(t, "^remove-eu-[0-9a-f]+$", op.Name)
	of, err := ClustersOfChange(context.Background(), nil, op)
	require.NoError(t, err)
	require.Equal(t, []string{"eu"}, of)

	got := RemovalContext(op.Spec.Target, &removed)
	require.Equal(t, map[string]interface{}{"namespace": "infra", "destroyed": true}, got)
	schema := cuecontext.New().CompileString(RemovalContextSchema(v2alpha1.OperationAttachScopeCluster))
	require.NoError(t, schema.Unify(schema.Context().Encode(got)).Validate(cue.Concrete(true)))
}
