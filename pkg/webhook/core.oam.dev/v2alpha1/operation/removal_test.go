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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

func removalTemplate(name string, scope v2alpha1.OperationAttachScope) *v2alpha1.OperationTemplate {
	tmpl := newTemplate("vela-system", step("a", oamoperation.RemoveStepType))
	tmpl.Name = name
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: scope, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "offboarding"}
	return tmpl
}

func deletedTenant(deleted bool) client.Object {
	t := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "live", Finalizers: []string{"tenant.oam.dev/finalizer"}}}
	if deleted {
		now := metav1.Now()
		t.DeletionTimestamp = &now
	}
	return t
}

func TestOnlyKubeVelaRemoves(t *testing.T) {
	enforced(t)
	goodbye := removalTemplate("goodbye", v2alpha1.OperationAttachScopeTenant)
	goodbye.Spec.RunAs.Requires = []v2alpha1.OperationAccess{{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}, ResourceNames: []string{"db"}}}
	for name, tc := range map[string]struct {
		who     string
		live    client.Object
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the Tenant controller starts it": {},
		"by anyone else":                     {who: "alice", refused: "only KubeVela writes it"},
		"for another":                        {change: func(op *v2alpha1.Operation) { op.Spec.Invoker.User = "alice" }, refused: "spec.invoker: Forbidden"},
		"of one nobody deleted":              {live: deletedTenant(false), refused: "Tenant acme is not being deleted"},
		"of one there was":                   {change: func(op *v2alpha1.Operation) { op.Spec.Removal.UID = "older" }, refused: "Tenant acme is not being deleted"},
		"of one there is not":                {change: func(op *v2alpha1.Operation) { op.Spec.Target.Name = "risk" }, refused: "Tenant risk is not being deleted"},
		"of nothing":                         {change: func(op *v2alpha1.Operation) { op.Spec.Target = nil }, refused: "it is of a component, an Application, a cluster, a Tenant, a Project or an addon"},
		"of a component": {change: func(op *v2alpha1.Operation) {
			op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "web"}
		}, refused: "it goes with a target of kind Component"},
		"that migrates too": {change: func(op *v2alpha1.Operation) {
			op.Spec.Migration = &v2alpha1.OperationMove{From: "a", To: "b", Revision: "v1"}
		}, refused: "it is of a component, an Application, a cluster, a Tenant, a Project or an addon"},
		"in the Tenant":               {change: func(op *v2alpha1.Operation) { op.Namespace = "payments-prod" }, refused: "it runs in vela-system"},
		"on a joined cluster":         {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"prod-us"} }, refused: "a removal runs in the hub"},
		"with a template not there":   {change: func(op *v2alpha1.Operation) { op.Spec.Template = "none" }, refused: "no OperationTemplate none"},
		"with that of a Project":      {change: func(op *v2alpha1.Operation) { op.Spec.Template = "bye" }, refused: "OperationTemplate bye is not for the removal of Tenant acme"},
		"that says it is of an addon": {change: func(op *v2alpha1.Operation) { op.Spec.Removal.Addon = &v2alpha1.OperationRemovedAddon{} }, refused: "it goes with a target of kind Addon"},
		"where its account may not":   {change: func(op *v2alpha1.Operation) { op.Spec.Removal.Namespace = "elsewhere" }, refused: "which may not in elsewhere"},
	} {
		t.Run(name, func(t *testing.T) {
			op := oamoperation.NewRemoval("goodbye", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"},
				v2alpha1.OperationRemoved{UID: "live", Namespace: "vela-tenant-acme", TenantPath: []string{"acme"}})
			who := vela
			if tc.who != "" {
				who = tc.who
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			live := tc.live
			if live == nil {
				live = deletedTenant(true)
			}
			hub := reviewing(t, "system:serviceaccount:vela-system:offboarding", map[string]bool{"get secrets/db in vela-tenant-acme": true},
				live, goodbye, removalTemplate("bye", v2alpha1.OperationAttachScopeProject))
			req := created(who, op)
			req.Namespace = op.Namespace
			resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
		})
	}

	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "mine"}, Spec: v2alpha1.OperationSpec{Template: "goodbye", Clusters: []string{"local"},
		Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, Invoker: &v2alpha1.OperationInvoker{User: "alice", Groups: []string{"payments-oncall"}}}}
	req := created("alice", op)
	req.Namespace = "vela-system"
	hub := authorClient(t, nil, deletedTenant(true), goodbye)
	resp := (&Validator{Client: hub, Live: hub, Decider: everything{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "a hook: KubeVela runs it when a Tenant is removed")
}

func TestOnlyKubeVelaRemovesAnAddon(t *testing.T) {
	enforced(t)
	drain := removalTemplate("drain", v2alpha1.OperationAttachScopeAddon)
	drain.Spec.Attach.Hook.Remove.Addon = "kafka"
	empty := removalTemplate("empty", v2alpha1.OperationAttachScopeAddon)
	empty.Spec.Attach.Hook.Remove.Addon = "redis"
	for name, tc := range map[string]struct {
		who     string
		kept    bool
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the Application controller starts it": {},
		"by anyone else":        {who: "alice", refused: "only KubeVela writes it"},
		"of one nobody deleted": {kept: true, refused: "Addon kafka is not being deleted"},
		"of one there was":      {change: func(op *v2alpha1.Operation) { op.Spec.Removal.UID = "older" }, refused: "Addon kafka is not being deleted"},
		"with another addon's":  {change: func(op *v2alpha1.Operation) { op.Spec.Template = "empty" }, refused: "OperationTemplate empty is not for the removal of Addon kafka"},
		"as a Tenant's": {change: func(op *v2alpha1.Operation) {
			op.Spec.Removal.Addon, op.Spec.Removal.TenantPath = nil, []string{"acme"}
		}, refused: "it goes with a target of kind Addon"},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka", UID: "live", Finalizers: []string{"app.oam.dev/resource-tracker-finalizer"}}}
			if !tc.kept {
				now := metav1.Now()
				app.DeletionTimestamp = &now
			}
			op := oamoperation.NewRemoval("drain", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"},
				v2alpha1.OperationRemoved{UID: "live", Namespace: "vela-system", Addon: &v2alpha1.OperationRemovedAddon{Version: "1.0.0"}})
			who := vela
			if tc.who != "" {
				who = tc.who
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			hub := authorClient(t, nil, app, drain, empty)
			req := created(who, op)
			req.Namespace = op.Namespace
			resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
		})
	}
}

func TestOnlyKubeVelaRemovesAnApplication(t *testing.T) {
	enforced(t)
	last := removalTemplate("last-backup", v2alpha1.OperationAttachScopeApplication)
	last.Spec.RunAs = nil
	drain := removalTemplate("drain", v2alpha1.OperationAttachScopeAddon)
	drain.Spec.Attach.Hook.Remove.Addon = "kafka"
	for name, tc := range map[string]struct {
		who     string
		kept    bool
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the Application controller starts it": {},
		"by anyone else":                   {who: "alice", refused: "only KubeVela writes it"},
		"of one nobody deleted":            {kept: true, refused: "Application payments is not being deleted"},
		"of one there was":                 {change: func(op *v2alpha1.Operation) { op.Spec.Removal.UID = "older" }, refused: "Application payments is not being deleted"},
		"with an addon's":                  {change: func(op *v2alpha1.Operation) { op.Spec.Template = "drain" }, refused: "OperationTemplate drain is not for the removal of Application payments"},
		"in another namespace":             {change: func(op *v2alpha1.Operation) { op.Spec.Removal.Namespace = "team" }, refused: "it runs in the Application's own namespace"},
		"in vela-system":                   {change: func(op *v2alpha1.Operation) { op.Namespace, op.Spec.Removal.Namespace = "vela-system", "vela-system" }, refused: "the platform's own"},
		"in another cluster":               {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"prod-eu"} }, refused: "a removal runs in the hub"},
		"with nothing said of what it had": {change: func(op *v2alpha1.Operation) { op.Spec.Removal.Application = nil }, refused: "it goes with a target of kind Application"},
	} {
		t.Run(name, func(t *testing.T) {
			app := payments()
			app.SetUID("live")
			app.SetFinalizers([]string{"app.oam.dev/resource-tracker-finalizer"})
			if !tc.kept {
				now := metav1.Now()
				app.SetDeletionTimestamp(&now)
			}
			op := oamoperation.NewRemoval("last-backup", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "payments"},
				v2alpha1.OperationRemoved{UID: "live", Namespace: "payments-prod", Application: &v2alpha1.OperationRemovedApplication{}})
			who := vela
			if tc.who != "" {
				who = tc.who
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			// The namespace has one of the same name, which is no hook.
			theirs := newTemplate("payments-prod")
			theirs.Name = "last-backup"
			hub := authorClient(t, nil, app, last, drain, theirs)
			resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), created(who, op))
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
		})
	}
}

func TestAnApplicationsRemovalIsAnsweredForByWhoeverMayOperateOnIt(t *testing.T) {
	enforced(t)
	last := removalTemplate("last-backup", v2alpha1.OperationAttachScopeApplication)
	last.Spec.RunAs = nil
	ask := func(action v2alpha1.OperationAction, granted ...string) string {
		was := oamoperation.NewRemoval("last-backup", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "payments"},
			v2alpha1.OperationRemoved{UID: "live", Namespace: "payments-prod", Application: &v2alpha1.OperationRemovedApplication{}})
		was.Spec.Invoker = &v2alpha1.OperationInvoker{User: vela}
		was.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: taken(last)}
		is, now := was.DeepCopy(), metav1.Now().Rfc3339Copy()
		is.Status.Request = &v2alpha1.OperationRequest{Action: action, By: "ann", Time: &now, Force: action == v2alpha1.OperationActionRestart}
		if action == v2alpha1.OperationActionRestart {
			is.Status.Request.Invoker = &v2alpha1.OperationInvoker{User: "ann", Groups: []string{"payments-oncall"}}
		}
		req := created("ann", is)
		req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created("ann", was).Object
		allow := map[string]bool{}
		for _, g := range granted {
			allow[g] = true
		}
		hub := childHub(t, last)
		resp := (&Validator{Client: hub, Live: hub, Decider: &grants{allow: allow}, Self: &Self{name: vela}}).Handle(context.Background(), req)
		if resp.Allowed {
			return ""
		}
		return resp.Result.Message
	}
	app, local, eu := "operate applications/payments in payments-prod", "operate virtualclusters/local in payments-prod", "operate virtualclusters/prod-eu in payments-prod"
	require.Empty(t, ask(v2alpha1.OperationActionRestart, app, local, eu))
	require.Contains(t, ask(v2alpha1.OperationActionRestart, local, eu), "ann may not operate on Application payments")
	require.Contains(t, ask(v2alpha1.OperationActionRestart, app, local), "prod-eu", "what it dispatches runs there")
	require.NotEmpty(t, ask(v2alpha1.OperationActionSkip, app, local, eu), "to operate on it is not to go on without the Operation")
	require.Empty(t, ask(v2alpha1.OperationActionSkip, "skip operationtemplates/vela-system.last-backup in payments-prod"))
}

func TestARemovalIsAnsweredForByWhoeverMayDeleteTheTarget(t *testing.T) {
	enforced(t)
	project := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}
	ask := func(target v2alpha1.OperationTarget, action v2alpha1.OperationAction, may map[string]bool, granted ...string) string {
		was := oamoperation.NewRemoval("goodbye", target, v2alpha1.OperationRemoved{UID: "live", Namespace: "acme-api", TenantPath: []string{"acme"}})
		was.Spec.Invoker = &v2alpha1.OperationInvoker{User: vela}
		tmpl := removalTemplate("goodbye", v2alpha1.OperationAttachScope(target.Kind))
		tmpl.Spec.Workflow.Steps[0].Meta = &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactSafe}
		was.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: taken(tmpl)}
		is, now := was.DeepCopy(), metav1.Now().Rfc3339Copy()
		is.Status.Request = &v2alpha1.OperationRequest{Action: action, By: "ann", Time: &now, Force: action == v2alpha1.OperationActionRestart}
		if action == v2alpha1.OperationActionRestart {
			is.Status.Request.Invoker = &v2alpha1.OperationInvoker{User: "ann", Groups: []string{"payments-oncall"}}
		}
		req := created("ann", is)
		req.Namespace, req.Operation, req.SubResource, req.OldObject = "vela-system", admissionv1.Update, "status", created("ann", was).Object
		allow := map[string]bool{}
		for _, g := range granted {
			allow[g] = true
		}
		hub := authorClient(t, may, tmpl)
		resp := (&Validator{Client: hub, Live: hub, Decider: &grants{allow: allow}, Self: &Self{name: vela}}).Handle(context.Background(), req)
		if resp.Allowed {
			return ""
		}
		return resp.Result.Message
	}
	tenant := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}
	require.Empty(t, ask(tenant, v2alpha1.OperationActionRestart, map[string]bool{"delete tenants/acme in ": true}))
	require.Contains(t, ask(tenant, v2alpha1.OperationActionRestart, nil), "ann may not delete Tenant acme")
	require.Empty(t, ask(project, v2alpha1.OperationActionRestart, map[string]bool{"delete projects/api in vela-tenant-acme": true}))
	require.Contains(t, ask(project, v2alpha1.OperationActionRestart, map[string]bool{"delete projects/api in vela-tenant-risk": true}), "ann may not delete Project api")

	addon := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"}
	require.Empty(t, ask(addon, v2alpha1.OperationActionRestart, map[string]bool{"delete applications/addon-kafka in vela-system": true}))
	require.Contains(t, ask(addon, v2alpha1.OperationActionRestart, map[string]bool{"delete applications/addon-redis in vela-system": true}), "ann may not delete Addon kafka")

	cluster := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}
	require.Empty(t, ask(cluster, v2alpha1.OperationActionRestart, map[string]bool{"delete spokeclusters/eu in acme-api": true}))
	require.Contains(t, ask(cluster, v2alpha1.OperationActionRestart, nil), "ann may not delete Cluster eu")

	require.NotEmpty(t, ask(tenant, v2alpha1.OperationActionSkip, map[string]bool{"delete tenants/acme in ": true}), "to delete it is not to go on without the Operation")
}

func TestARemovalIsCheckedWhenItIsWritten(t *testing.T) {
	may := map[string]bool{"get workflowstepdefinitions/remove-target in vela-system": true, "use serviceaccounts/offboarding in vela-system": true}
	ask := func(tmpl *v2alpha1.OperationTemplate, there ...client.Object) string {
		c := authorClient(t, may, append(there, stepDefinition("vela-system", oamoperation.RemoveStepType, nil))...)
		return (&TemplateValidator{Client: c}).Handle(context.Background(), templateRequest(t, tmpl, nil)).Result.Message
	}
	tenant, project := v2alpha1.OperationAttachScopeTenant, v2alpha1.OperationAttachScopeProject
	require.Empty(t, ask(removalTemplate("goodbye", tenant), removalTemplate("bye", project)))
	require.Contains(t, ask(removalTemplate("again", tenant), removalTemplate("goodbye", tenant)), "OperationTemplate goodbye runs when a Tenant is removed")

	of := func(name, addon string) *v2alpha1.OperationTemplate {
		tmpl := removalTemplate(name, v2alpha1.OperationAttachScopeAddon)
		tmpl.Spec.Attach.Hook.Remove.Addon = addon
		return tmpl
	}
	require.Empty(t, ask(of("drain", "kafka"), of("empty", "redis"), removalTemplate("goodbye", tenant)))
	require.Contains(t, ask(of("again", "kafka"), of("drain", "kafka")), "OperationTemplate drain runs when addon kafka is removed")
	addon := of("drain", "kafka")
	addon.Spec.Workflow.Steps[0].If = "$(context.removal.version != '1.0.0' && 'local' in context.removal.clusters)"
	require.Empty(t, ask(addon))
	addon.Spec.Workflow.Steps[0].If = "$(context.removal.projects.size() > 0)"
	require.Contains(t, ask(addon), "projects")

	each := func(name string, change func(*v2alpha1.OperationTemplate)) *v2alpha1.OperationTemplate {
		tmpl := removalTemplate(name, v2alpha1.OperationAttachScopeApplication)
		if change != nil {
			change(tmpl)
		}
		return tmpl
	}
	warned := func(tmpl *v2alpha1.OperationTemplate, there client.Object) []string {
		c := authorClient(t, may, there, stepDefinition("vela-system", oamoperation.RemoveStepType, nil))
		resp := (&TemplateValidator{Client: c}).Handle(context.Background(), templateRequest(t, tmpl, nil))
		require.True(t, resp.Allowed, resp.Result)
		return resp.Warnings
	}
	require.Contains(t, strings.Join(warned(each("one", nil), each("two", nil)), "\n"), "OperationTemplate two is for the removal of every Application too")
	databases := each("two", func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.RequiredComponentTypes = []string{"postgres"} })
	require.NotContains(t, strings.Join(warned(each("one", nil), databases), "\n"), "every Application too")
	for when, refused := range map[string]string{
		"$(context.appName != 'x' && context.removal.components.exists(c, c.type == 'postgres') && 'prod-eu' in context.removal.clusters)": "",
		"$(context.appRevision == 'x')": "appRevision",
	} {
		is := ask(each("one", func(o *v2alpha1.OperationTemplate) { o.Spec.Workflow.Steps[0].If = when }))
		if refused == "" {
			require.Empty(t, is)
		} else {
			require.Contains(t, is, refused, "it would not be there once the Application is gone")
		}
	}

	cluster := func(name string, labels map[string]string, when string) *v2alpha1.OperationTemplate {
		tmpl := removalTemplate(name, v2alpha1.OperationAttachScopeCluster)
		if labels != nil {
			tmpl.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchLabels: labels}
		}
		tmpl.Spec.Workflow.Steps[0].If = when
		return tmpl
	}
	require.Contains(t, strings.Join(warned(cluster("one", nil, ""), cluster("two", nil, "")), "\n"), "OperationTemplate two is for the removal of every cluster too")
	require.NotContains(t, strings.Join(warned(cluster("one", nil, ""), cluster("two", map[string]string{"env": "prod"}, "")), "\n"), "every cluster too")
	require.Empty(t, ask(cluster("one", nil, "$(context.removal.destroyed && context.spokeCluster.applications.size() > 0)")))
	require.Contains(t, ask(cluster("one", nil, "$(context.removal.projects.size() > 0)")), "projects")

	reads := removalTemplate("goodbye", tenant)
	reads.Spec.Workflow.Steps[0].If = "$(context.removal.projects.map(p, p.namespace).size() > 0 && context.tenant.name == 'acme')"
	require.Empty(t, ask(reads))
	reads.Spec.Workflow.Steps[0].If = "$(context.removal.why == 'cost')"
	require.Contains(t, ask(reads), "why")
}

func leavingTemplate(name string, labels map[string]string, of ...string) *v2alpha1.OperationTemplate {
	tmpl := removalTemplate(name, v2alpha1.OperationAttachScopeComponent)
	tmpl.Labels, tmpl.Spec.RunAs, tmpl.Spec.Attach.AllowedComponentTypes = labels, nil, of
	return tmpl
}

func leaving(template string) *v2alpha1.Operation {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: "payments", UID: "live"}}
	return oamoperation.NewLeaving(template, app, oamoperation.Left{Component: "db", Cluster: "prod-eu",
		Is: v2alpha1.OperationLeavingComponent{Type: "postgres", Revision: "payments-v2", Namespace: "payments-prod"}}, 0)
}

func TestOnlyKubeVelaStartsTheOperationOfAComponentThatLeaves(t *testing.T) {
	enforced(t)
	for name, tc := range map[string]struct {
		who     string
		deleted bool
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the Application controller starts it": {},
		"once its Application is deleted":         {deleted: true},
		"by anyone else":                          {who: "alice", refused: "only KubeVela writes it"},
		"of an Application there was":             {change: func(op *v2alpha1.Operation) { op.Spec.Removal.UID = "older" }, refused: "Application payments is not there"},
		"with one for another type":               {change: func(op *v2alpha1.Operation) { op.Spec.Template = "drain" }, refused: "OperationTemplate drain is not for the removal of a component of type postgres"},
		"with one that is no hook of it":          {change: func(op *v2alpha1.Operation) { op.Spec.Template = "last-backup" }, refused: "OperationTemplate last-backup is not for the removal"},
		"in another namespace":                    {change: func(op *v2alpha1.Operation) { op.Spec.Removal.Namespace = "team" }, refused: "it runs in the Application's own namespace"},
		"in vela-system":                          {change: func(op *v2alpha1.Operation) { op.Namespace, op.Spec.Removal.Namespace = "vela-system", "vela-system" }, refused: "the platform's own"},
		"in two clusters":                         {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"prod-eu", "prod-us"} }, refused: "a component leaves one cluster at a time"},
		"of its Application": {change: func(op *v2alpha1.Operation) {
			op.Spec.Target.Kind, op.Spec.Target.Application = v2alpha1.OperationTargetApplication, ""
		}, refused: "it goes with a target of kind"},
	} {
		t.Run(name, func(t *testing.T) {
			app := payments()
			app.SetUID("live")
			app.SetFinalizers([]string{"app.oam.dev/resource-tracker-finalizer"})
			if tc.deleted {
				now := metav1.Now()
				app.SetDeletionTimestamp(&now)
			}
			op, who := leaving("backup"), vela
			if tc.who != "" {
				who = tc.who
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			last := removalTemplate("last-backup", v2alpha1.OperationAttachScopeApplication)
			hub := authorClient(t, nil, app, leavingTemplate("backup", nil, "postgres"), leavingTemplate("drain", nil, "kafka"), last)
			req := created(who, op)
			req.Namespace = op.Namespace
			resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
		})
	}
}

func TestTheOperationOfAComponentThatLeavesIsAnsweredForByWhoeverMayOperateOnIt(t *testing.T) {
	enforced(t)
	backup := leavingTemplate("backup", nil, "postgres")
	ask := func(action v2alpha1.OperationAction, granted ...string) string {
		was := leaving("backup")
		was.Spec.Invoker = &v2alpha1.OperationInvoker{User: vela}
		was.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: taken(backup)}
		is, now := was.DeepCopy(), metav1.Now().Rfc3339Copy()
		is.Status.Request = &v2alpha1.OperationRequest{Action: action, By: "ann", Time: &now, Force: action == v2alpha1.OperationActionRestart}
		if action == v2alpha1.OperationActionRestart {
			is.Status.Request.Invoker = &v2alpha1.OperationInvoker{User: "ann", Groups: []string{"payments-oncall"}}
		}
		req := created("ann", is)
		req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created("ann", was).Object
		allow := map[string]bool{}
		for _, g := range granted {
			allow[g] = true
		}
		hub := childHub(t, backup)
		resp := (&Validator{Client: hub, Live: hub, Decider: &grants{allow: allow}, Self: &Self{name: vela}}).Handle(context.Background(), req)
		if resp.Allowed {
			return ""
		}
		return resp.Result.Message
	}
	app, eu := "operate applications/payments in payments-prod", "operate virtualclusters/prod-eu in payments-prod"
	require.Empty(t, ask(v2alpha1.OperationActionRestart, app, eu))
	require.Contains(t, ask(v2alpha1.OperationActionRestart, eu), "ann may not operate on Application payments")
	require.Contains(t, ask(v2alpha1.OperationActionRestart, app), "prod-eu")
	require.NotEmpty(t, ask(v2alpha1.OperationActionSkip, app, eu), "to operate on it is not to go on without the Operation")
	require.Empty(t, ask(v2alpha1.OperationActionSkip, "skip operationtemplates/vela-system.backup in payments-prod"))
}

func TestTheTemplateOfAComponentThatLeavesIsCheckedWhenItIsWritten(t *testing.T) {
	may := map[string]bool{"get workflowstepdefinitions/remove-target in vela-system": true}
	ask := func(tmpl *v2alpha1.OperationTemplate, there ...client.Object) string {
		c := authorClient(t, may, append(there, stepDefinition("vela-system", oamoperation.RemoveStepType, nil))...)
		return (&TemplateValidator{Client: c}).Handle(context.Background(), templateRequest(t, tmpl, nil)).Result.Message
	}
	crate := map[string]string{"definition.oam.dev/crate": "data"}
	theirs := leavingTemplate("theirs", crate, "postgres")
	require.Empty(t, ask(leavingTemplate("ours", nil, "postgres"), theirs), "the platform's goes before a crate's")
	require.Contains(t, ask(leavingTemplate("more", crate, "mysql", "postgres"), theirs), "OperationTemplate theirs runs when a component of type mysql or postgres is removed")
	require.Contains(t, ask(leavingTemplate("ours", nil, "postgres"), leavingTemplate("first", nil, "postgres")), "OperationTemplate first runs when")
	require.Contains(t, ask(leavingTemplate("ours", nil)), "spec.attach.allowedComponentTypes")

	reads := leavingTemplate("ours", nil, "postgres")
	reads.Spec.Workflow.Steps[0].If = "$(context.removal.type == 'postgres' && context.removal.component != '' && context.appName != '' && context.componentName != '')"
	require.Empty(t, ask(reads))
	reads.Spec.Workflow.Steps[0].If = "$(context.removal.version != '')"
	require.Contains(t, ask(reads), "version")
}

func TestOnlyKubeVelaRemovesACluster(t *testing.T) {
	enforced(t)
	export, us := removalTemplate("export", v2alpha1.OperationAttachScopeCluster), removalTemplate("us", v2alpha1.OperationAttachScopeCluster)
	us.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"region": "us"}}
	deleted := func(yes bool) client.Object {
		sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "live", Finalizers: []string{v1beta1.SpokeClusterRemovalFinalizer}}}
		if yes {
			now := metav1.Now()
			sc.DeletionTimestamp = &now
		}
		return sc
	}
	for name, tc := range map[string]struct {
		who     string
		live    client.Object
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the blueprint controller starts it": {},
		"by anyone else":                        {who: "alice", refused: "only KubeVela writes it"},
		"of one nobody deleted":                 {live: deleted(false), refused: "Cluster eu is not being deleted"},
		"of one there was":                      {change: func(op *v2alpha1.Operation) { op.Spec.Removal.UID = "older" }, refused: "Cluster eu is not being deleted"},
		"in another namespace":                  {change: func(op *v2alpha1.Operation) { op.Namespace = "vela-system" }, refused: "it runs in the SpokeCluster's own namespace"},
		"in the hub":                            {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"local"} }, refused: "a cluster's removal runs in that cluster"},
		"in another cluster too":                {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"eu", "us"} }, refused: "a cluster's removal runs in that cluster"},
		"that says nothing of it": {change: func(op *v2alpha1.Operation) {
			op.Spec.Removal.Cluster, op.Spec.Removal.TenantPath = nil, []string{"acme"}
		}, refused: "it goes with a target of kind Cluster"},
		"with that of a Tenant": {change: func(op *v2alpha1.Operation) { op.Spec.Template = "goodbye" }, refused: "OperationTemplate goodbye is not for the removal of Cluster eu"},
		"with another region's": {change: func(op *v2alpha1.Operation) { op.Spec.Template = "us" }, refused: "OperationTemplate us is not for cluster eu"},
	} {
		t.Run(name, func(t *testing.T) {
			op := oamoperation.NewRemoval("export", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"},
				v2alpha1.OperationRemoved{UID: "live", Namespace: "infra", Cluster: &v2alpha1.OperationRemovedCluster{}})
			who, live := vela, tc.live
			if tc.who != "" {
				who = tc.who
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			if live == nil {
				live = deleted(true)
			}
			hub := reviewing(t, "system:serviceaccount:infra:offboarding", nil, live, export, us, removalTemplate("goodbye", v2alpha1.OperationAttachScopeTenant))
			req := created(who, op)
			req.Namespace = op.Namespace
			resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
		})
	}
}
