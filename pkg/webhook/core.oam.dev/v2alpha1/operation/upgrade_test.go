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

func upgradeTemplate(name, addon, from, to string) *v2alpha1.OperationTemplate {
	tmpl := newTemplate("vela-system", step("a", oamoperation.UpgradeStepType))
	tmpl.Name = name
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon,
		Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Addon: addon, From: from, To: to}}}
	tmpl.Spec.RunAs = &v2alpha1.OperationRunAs{ServiceAccountName: "offboarding"}
	return tmpl
}

func kafkaUpgrade(app *v1beta1.Application) *v2alpha1.Operation {
	return oamoperation.NewUpgrade("two", app, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"},
		v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1"}, nil)
}

func kafkaAt(version string) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka", UID: "live", Finalizers: []string{"app.oam.dev/resource-tracker-finalizer"},
		Labels: map[string]string{"addons.oam.dev/name": "kafka", "addons.oam.dev/version": version}}}
}

func TestOnlyKubeVelaUpgradesAnAddon(t *testing.T) {
	enforced(t)
	two := upgradeTemplate("two", "kafka", "<2.0.0", ">=2.0.0")
	two.Spec.RunAs.Requires = []v2alpha1.OperationAccess{{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}, ResourceNames: []string{"db"}}}
	now := metav1.Now()
	going := kafkaAt("2.0.0")
	going.DeletionTimestamp = &now
	for name, tc := range map[string]struct {
		who     string
		live    *v1beta1.Application
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the Application controller starts it": {},
		"by anyone else":            {who: "alice", refused: "only KubeVela writes it"},
		"for another":               {change: func(op *v2alpha1.Operation) { op.Spec.Invoker.User = "alice" }, refused: "spec.invoker: Forbidden"},
		"of one at another version": {live: kafkaAt("1.0.0"), refused: "addon kafka is not moving to version 2.0.0"},
		"of one being removed":      {live: going, refused: "addon kafka is not moving to version 2.0.0"},
		"of one there was":          {change: func(op *v2alpha1.Operation) { op.Spec.Upgrade.UID = "older" }, refused: "addon kafka is not moving"},
		"of nothing":                {change: func(op *v2alpha1.Operation) { op.Spec.Target = nil }, refused: "it is of an addon"},
		"of a Tenant":               {change: func(op *v2alpha1.Operation) { op.Spec.Target.Kind = v2alpha1.OperationTargetTenant }, refused: "it goes with a target of kind Tenant"},
		"that removes too":          {change: func(op *v2alpha1.Operation) { op.Spec.Removal = &v2alpha1.OperationRemoved{UID: "live"} }, refused: "nothing else happens to it"},
		"that migrates too":         {change: func(op *v2alpha1.Operation) { op.Spec.Migration = &v2alpha1.OperationMove{From: "a", To: "b"} }, refused: "nothing else happens to it"},
		"elsewhere":                 {change: func(op *v2alpha1.Operation) { op.Namespace = "payments-prod" }, refused: "it runs in vela-system"},
		"on a joined cluster":       {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"prod-us"} }, refused: "an upgrade runs in the hub"},
		"with a template not there": {change: func(op *v2alpha1.Operation) { op.Spec.Template = "none" }, refused: "no OperationTemplate none"},
		"with another addon's":      {change: func(op *v2alpha1.Operation) { op.Spec.Template = "redis" }, refused: "OperationTemplate redis is not for the upgrade of addon kafka from 1.0.0 to 2.0.0"},
		"with that of another move": {change: func(op *v2alpha1.Operation) { op.Spec.Template = "three" }, refused: "OperationTemplate three is not for the upgrade"},
		"where its account may not": {change: func(op *v2alpha1.Operation) { op.Spec.Upgrade.Namespace = "elsewhere" }, refused: "which may not in elsewhere"},
	} {
		t.Run(name, func(t *testing.T) {
			op := kafkaUpgrade(kafkaAt("2.0.0"))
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
				live = kafkaAt("2.0.0")
			}
			hub := reviewing(t, "system:serviceaccount:vela-system:offboarding", map[string]bool{"get secrets/db in vela-system": true},
				live, two, upgradeTemplate("three", "kafka", ">=2.0.0", ">=3.0.0"), upgradeTemplate("redis", "redis", "", ""))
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

// restartsUpgrade is why ann, who may only do may, may not have op, an upgrade with tmpl that failed, run again, or "".
func restartsUpgrade(t *testing.T, was *v2alpha1.Operation, tmpl *v2alpha1.OperationTemplate, may string) string {
	t.Helper()
	was.Spec.Invoker = &v2alpha1.OperationInvoker{User: vela}
	tmpl.Spec.Workflow.Steps[0].Meta = &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactSafe}
	was.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: taken(tmpl)}
	is, now := was.DeepCopy(), metav1.Now().Rfc3339Copy()
	is.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, By: "ann", Time: &now, Force: true,
		Invoker: &v2alpha1.OperationInvoker{User: "ann", Groups: []string{"payments-oncall"}}}
	req := created("ann", is)
	req.Namespace, req.Operation, req.SubResource, req.OldObject = "vela-system", admissionv1.Update, "status", created("ann", was).Object
	hub := authorClient(t, map[string]bool{may: true}, tmpl)
	resp := (&Validator{Client: hub, Live: hub, Decider: &grants{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
	if resp.Allowed {
		return ""
	}
	return resp.Result.Message
}

func TestAnUpgradeIsAnsweredForByWhoeverMayUpgradeTheAddon(t *testing.T) {
	enforced(t)
	ask := func(may string) string {
		return restartsUpgrade(t, kafkaUpgrade(kafkaAt("2.0.0")), upgradeTemplate("two", "kafka", "", ""), may)
	}
	require.Empty(t, ask("update applications/addon-kafka in vela-system"))
	require.Contains(t, ask("update applications/addon-redis in vela-system"), "ann may not update Addon kafka")
	require.Contains(t, ask("delete applications/addon-kafka in vela-system"), "ann may not update Addon kafka")
}

func TestAnUpgradeIsCheckedWhenItIsWritten(t *testing.T) {
	may := map[string]bool{"get workflowstepdefinitions/upgrade-target in vela-system": true, "use serviceaccounts/offboarding in vela-system": true}
	ask := func(noRevisions bool, tmpl *v2alpha1.OperationTemplate, there ...client.Object) string {
		c := authorClient(t, may, append(there, stepDefinition("vela-system", oamoperation.UpgradeStepType, nil))...)
		return (&TemplateValidator{Client: c, NoRevisions: noRevisions}).Handle(context.Background(), templateRequest(t, tmpl, nil)).Result.Message
	}
	two := upgradeTemplate("two", "kafka", "<2.0.0", ">=2.0.0")
	require.Empty(t, ask(false, two, upgradeTemplate("three", "kafka", ">=2.0.0", ""), upgradeTemplate("redis", "redis", "", "")))
	require.Contains(t, ask(false, two, upgradeTemplate("any", "kafka", "", "")), "OperationTemplate any is for some of the same upgrades of addon kafka")
	require.Contains(t, ask(true, two), "this hub keeps no ApplicationRevisions")
	two.Spec.Workflow.Steps[0].If = "$(context.upgrade.from.startsWith('1.') && 'local' in context.upgrade.clusters)"
	require.Empty(t, ask(false, two))
	two.Spec.Workflow.Steps[0].If = "$(context.upgrade.version == '2.0.0')"
	require.Contains(t, ask(false, two), "version")
}

func blueprintUpgrade(name, blueprint, from, to string) *v2alpha1.OperationTemplate {
	tmpl := upgradeTemplate(name, "", from, to)
	tmpl.Spec.Attach.Scope, tmpl.Spec.Attach.Hook.Upgrade.Blueprint = v2alpha1.OperationAttachScopeTenant, blueprint
	return tmpl
}

func acmeUpgrade() *v2alpha1.Operation {
	acme := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "live"}}
	return oamoperation.NewUpgrade("two", acme, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"},
		v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-tenant-acme", From: "1.0.0", To: "2.0.0", Revision: "standard-v1.0.0",
			Tenant: &v2alpha1.OperationUpgradedTenant{Blueprint: "standard", BlueprintNamespace: "vela-system", Path: []string{"acme"}}}, nil)
}

func TestOnlyKubeVelaUpgradesATenant(t *testing.T) {
	enforced(t)
	two := blueprintUpgrade("two", "standard", "<2.0.0", ">=2.0.0")
	two.Spec.RunAs.Requires = []v2alpha1.OperationAccess{{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}, ResourceNames: []string{"db"}}}
	for name, tc := range map[string]struct {
		who     string
		live    client.Object
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the Tenant controller starts it": {},
		"by anyone else":                     {who: "alice", refused: "only KubeVela writes it"},
		"of one being removed":               {live: deletedTenant(true), refused: "blueprint standard is not moving to version 2.0.0"},
		"of one there was":                   {change: func(op *v2alpha1.Operation) { op.Spec.Upgrade.UID = "older" }, refused: "is not moving to version 2.0.0"},
		"of an addon":                        {change: func(op *v2alpha1.Operation) { op.Spec.Target.Kind = v2alpha1.OperationTargetAddon }, refused: "it goes with a target of kind Tenant"},
		"of a Project":                       {change: func(op *v2alpha1.Operation) { op.Spec.Target.Kind = v2alpha1.OperationTargetProject }, refused: "it is of an addon, a Tenant or a cluster"},
		"in the Tenant":                      {change: func(op *v2alpha1.Operation) { op.Namespace = "vela-tenant-acme" }, refused: "it runs in vela-system"},
		"with another blueprint's":           {change: func(op *v2alpha1.Operation) { op.Spec.Template = "gold" }, refused: "OperationTemplate gold is not for the upgrade of blueprint standard"},
		"with an addon's":                    {change: func(op *v2alpha1.Operation) { op.Spec.Template = "addon" }, refused: "OperationTemplate addon is not for the upgrade of blueprint standard"},
		"with that of another namespace's":   {change: func(op *v2alpha1.Operation) { op.Spec.Upgrade.Tenant.BlueprintNamespace = "platform" }, refused: "OperationTemplate two is not for the upgrade"},
		"where its account may not":          {change: func(op *v2alpha1.Operation) { op.Spec.Upgrade.Namespace = "elsewhere" }, refused: "which may not in elsewhere"},
	} {
		t.Run(name, func(t *testing.T) {
			op, who, live := acmeUpgrade(), vela, tc.live
			if tc.who != "" {
				who = tc.who
			}
			if live == nil {
				live = deletedTenant(false)
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			hub := reviewing(t, "system:serviceaccount:vela-system:offboarding", map[string]bool{"get secrets/db in vela-tenant-acme": true},
				live, two, blueprintUpgrade("gold", "gold", "", ""), upgradeTemplate("addon", "standard", "", ""))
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

func TestATenantsUpgradeIsAnsweredForByWhoeverMayChangeIt(t *testing.T) {
	enforced(t)
	require.Empty(t, restartsUpgrade(t, acmeUpgrade(), blueprintUpgrade("two", "standard", "", ""), "update tenants/acme in "))
	require.Contains(t, restartsUpgrade(t, acmeUpgrade(), blueprintUpgrade("two", "standard", "", ""), "delete tenants/acme in "), "ann may not update Tenant acme")
}

func TestATenantsUpgradeIsCheckedWhenItIsWritten(t *testing.T) {
	may := map[string]bool{"get workflowstepdefinitions/upgrade-target in vela-system": true, "use serviceaccounts/offboarding in vela-system": true}
	ask := func(noRevisions bool, tmpl *v2alpha1.OperationTemplate, there ...client.Object) string {
		c := authorClient(t, may, append(there, stepDefinition("vela-system", oamoperation.UpgradeStepType, nil))...)
		return (&TemplateValidator{Client: c, NoRevisions: noRevisions}).Handle(context.Background(), templateRequest(t, tmpl, nil)).Result.Message
	}
	two := blueprintUpgrade("two", "standard", "<2.0.0", ">=2.0.0")
	require.Empty(t, ask(true, two, upgradeTemplate("addon", "standard", "", ""), blueprintUpgrade("gold", "gold", "", "")), "a Tenant's versions are its blueprint's")
	require.Contains(t, ask(false, two, blueprintUpgrade("any", "standard", "", "")), "OperationTemplate any is for some of the same upgrades of blueprint standard")
	two.Spec.Workflow.Steps[0].If = "$(context.upgrade.blueprint == 'standard' && context.upgrade.projects.exists(p, p.name == 'api') && context.tenant.name != '')"
	require.Empty(t, ask(false, two))
	two.Spec.Workflow.Steps[0].If = "$(context.upgrade.addon == 'kafka')"
	require.Contains(t, ask(false, two), "addon")
}

func clusterUpgrade(name, blueprint, region string) *v2alpha1.OperationTemplate {
	tmpl := upgradeTemplate(name, "", "<2.0.0", ">=2.0.0")
	tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeCluster
	tmpl.Spec.Attach.Hook.Upgrade.Blueprint, tmpl.Spec.Attach.Hook.Upgrade.Namespace = blueprint, "infra"
	if region != "" {
		tmpl.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"region": region}}
	}
	return tmpl
}

func euUpgrade() *v2alpha1.Operation {
	eu := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "live"}}
	return oamoperation.NewUpgrade("two", eu, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"},
		v2alpha1.OperationUpgraded{UID: "live", Namespace: "infra", From: "1.0.0", To: "2.0.0", Revision: "standard-v1.0.0", Clusters: []string{"eu"},
			Cluster: &v2alpha1.OperationUpgradedCluster{Blueprint: "standard"}}, nil)
}

func TestOnlyKubeVelaUpgradesACluster(t *testing.T) {
	enforced(t)
	now := metav1.Now()
	for name, tc := range map[string]struct {
		who     string
		live    func(*v1beta1.SpokeCluster)
		change  func(*v2alpha1.Operation)
		refused string
	}{
		"as the blueprint controller starts it": {},
		"as a rollout starts it": {live: func(sc *v1beta1.SpokeCluster) {
			sc.Spec.BlueprintRef.Revision, sc.Status.Rollout = "", &v1beta1.SpokeClusterRollout{Name: "r", To: "standard-v2.0.0"}
		}},
		"by anyone else":           {who: "alice", refused: "only KubeVela writes it"},
		"of one that stays":        {live: func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "standard-v1.0.0" }, refused: "is not moving to version 2.0.0"},
		"of one that has moved":    {live: func(sc *v1beta1.SpokeCluster) { sc.Status.DispatchedRevision = "standard-v2.0.0" }, refused: "is not moving to version 2.0.0"},
		"of one being removed":     {live: func(sc *v1beta1.SpokeCluster) { sc.DeletionTimestamp = &now }, refused: "is not moving to version 2.0.0"},
		"of one there was":         {change: func(op *v2alpha1.Operation) { op.Spec.Upgrade.UID = "older" }, refused: "is not moving to version 2.0.0"},
		"of a Tenant":              {change: func(op *v2alpha1.Operation) { op.Spec.Target.Kind = v2alpha1.OperationTargetTenant }, refused: "it goes with a target of kind Tenant"},
		"of an addon":              {change: func(op *v2alpha1.Operation) { op.Spec.Target.Kind = v2alpha1.OperationTargetAddon }, refused: "it goes with a target of kind Cluster"},
		"in another namespace":     {change: func(op *v2alpha1.Operation) { op.Namespace = "vela-system" }, refused: "it runs in the SpokeCluster's own namespace"},
		"in the hub":               {change: func(op *v2alpha1.Operation) { op.Spec.Clusters = []string{"local"} }, refused: "a cluster's upgrade runs in that cluster"},
		"with another region's":    {change: func(op *v2alpha1.Operation) { op.Spec.Template = "us" }, refused: "OperationTemplate us is not for cluster eu"},
		"with another blueprint's": {change: func(op *v2alpha1.Operation) { op.Spec.Template = "edge" }, refused: "OperationTemplate edge is not for the upgrade"},
	} {
		t.Run(name, func(t *testing.T) {
			sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "live", Labels: map[string]string{"region": "eu"}, Finalizers: []string{"x/y"}},
				Spec: v1beta1.SpokeClusterSpec{BlueprintRef: &v1beta1.BlueprintReference{Name: "standard", Revision: "standard-v2.0.0"}}, Status: v1beta1.SpokeClusterStatus{DispatchedRevision: "standard-v1.0.0"}}
			if tc.live != nil {
				tc.live(sc)
			}
			op, who := euUpgrade(), vela
			if tc.who != "" {
				who = tc.who
			}
			op.Spec.Invoker = &v2alpha1.OperationInvoker{User: who, Groups: []string{"payments-oncall"}}
			if tc.change != nil {
				tc.change(op)
			}
			hub := reviewing(t, "system:serviceaccount:infra:offboarding", nil, sc, clusterUpgrade("two", "standard", "eu"), clusterUpgrade("us", "standard", "us"), clusterUpgrade("edge", "edge", ""))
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

func TestAClustersUpgradeIsAnsweredForByWhoeverMayRollItOut(t *testing.T) {
	enforced(t)
	ask := func(may string) string {
		return restartsUpgrade(t, euUpgrade(), clusterUpgrade("two", "standard", ""), may)
	}
	require.Empty(t, ask("update spokeclusters/eu in infra"))
	require.Empty(t, ask("operate virtualclusters/eu in infra"))
	require.Contains(t, ask("delete spokeclusters/eu in infra"), "ann may not update Cluster eu")
}

func TestAClustersUpgradeIsCheckedWhenItIsWritten(t *testing.T) {
	may := map[string]bool{"get workflowstepdefinitions/upgrade-target in vela-system": true, "use serviceaccounts/offboarding in vela-system": true}
	ask := func(tmpl *v2alpha1.OperationTemplate, there ...client.Object) string {
		c := authorClient(t, may, append(there, stepDefinition("vela-system", oamoperation.UpgradeStepType, nil))...)
		return (&TemplateValidator{Client: c, NoRevisions: true}).Handle(context.Background(), templateRequest(t, tmpl, nil)).Result.Message
	}
	two := clusterUpgrade("two", "standard", "eu")
	require.Empty(t, ask(two, clusterUpgrade("us", "standard", "us"), clusterUpgrade("any", "standard", "")))
	require.Contains(t, ask(two, clusterUpgrade("same", "standard", "eu")), "OperationTemplate same is for some of the same upgrades")
	two.Spec.Workflow.Steps[0].If = "$(context.upgrade.blueprint == 'standard' && context.spokeCluster.region == 'eu')"
	require.Empty(t, ask(two))
	two.Spec.Workflow.Steps[0].If = "$(context.upgrade.projects.size() > 0)"
	require.Contains(t, ask(two), "projects")
}
