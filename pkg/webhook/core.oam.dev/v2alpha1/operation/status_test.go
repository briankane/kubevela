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
	"maps"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

const vela = "system:serviceaccount:vela-system:kubevela-vela-core"

// statusWrite is who changing the status of an Operation from was to is.
func statusWrite(who string, was, is v2alpha1.OperationStatus) admission.Request {
	raw := func(st v2alpha1.OperationStatus) runtime.RawExtension {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: "run"}, Status: st,
			Spec: v2alpha1.OperationSpec{Template: "s3-backup", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Clusters: []string{"local", "prod-eu"},
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}}}
		b, _ := json.Marshal(op)
		return runtime.RawExtension{Raw: b}
	}
	return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update, SubResource: "status",
		Namespace: "payments-prod", Name: "run", UserInfo: authnv1.UserInfo{Username: who}, Object: raw(is), OldObject: raw(was)}}
}

func TestOnlyKubeVelaWritesTheStatusBeyondARequest(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	require.NoError(t, configv1alpha1.AddToScheme(s))
	// The template asks more now than when the Operation started, which is what counts.
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(template("vela-system", "s3-backup", "Irreversible")).Build()
	may := map[string]bool{"invoke operationtemplates/vela-system.s3-backup in payments-prod": true, "operate applications/payments in payments-prod": true,
		"operate virtualclusters/local in payments-prod": true, "operate virtualclusters/prod-eu in payments-prod": true}
	onlyEU := maps.Clone(may)
	delete(onlyEU, "operate virtualclusters/local in payments-prod")
	now := metav1.Now().Rfc3339Copy()
	ran := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local"}, {Cluster: "prod-eu"}}, Attempts: []v2alpha1.OperationAttempt{{Action: "resume", By: "bob"}},
		Template: &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: "s3-backup"}}
	with := func(st v2alpha1.OperationStatus, change func(*v2alpha1.OperationStatus)) v2alpha1.OperationStatus {
		out := *st.DeepCopy()
		change(&out)
		return out
	}
	asks := func(st v2alpha1.OperationStatus, action v2alpha1.OperationAction, by string) v2alpha1.OperationStatus {
		return with(st, func(st *v2alpha1.OperationStatus) {
			st.Request = &v2alpha1.OperationRequest{Action: action, By: by, Time: &now}
			if action == v2alpha1.OperationActionRestart {
				st.Request.Invoker = &v2alpha1.OperationInvoker{User: by}
			}
		})
	}
	in := func(cluster string, st v2alpha1.OperationStatus) v2alpha1.OperationStatus {
		return with(st, func(st *v2alpha1.OperationStatus) { st.Request.Cluster = cluster })
	}
	allUS := maps.Clone(may)
	allUS["operate virtualclusters/prod-us in payments-prod"] = true
	suspended := with(ran, func(st *v2alpha1.OperationStatus) { st.Phase = v2alpha1.OperationPhaseSuspended })
	held := with(suspended, func(st *v2alpha1.OperationStatus) {
		st.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "local"}}
		st.Approval = &v2alpha1.OperationApprovalStatus{WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "local", Step: "wipe"}}, Needed: 1}
	})
	approver := map[string]bool{"approve operationtemplates/vela-system.s3-backup in payments-prod": true}
	both := map[string]bool{"approve operationtemplates/vela-system.s3-backup in payments-prod": true}
	for k := range may {
		both[k] = true
	}
	forged := with(ran, func(st *v2alpha1.OperationStatus) { st.Phase = v2alpha1.OperationPhaseSucceeded })
	for name, tc := range map[string]struct {
		who     string
		was, is v2alpha1.OperationStatus
		may     map[string]bool
		refused string
	}{
		"KubeVela writes what it likes":            {who: vela, was: ran, is: forged},
		"KubeVela clears a request":                {who: vela, was: asks(ran, "restart", "ann"), is: ran},
		"nobody else sets the phase":               {who: "ann", was: ran, is: forged, may: may, refused: "status: Forbidden: KubeVela writes it"},
		"nor beside a request":                     {who: "ann", was: ran, is: asks(forged, "restart", "ann"), may: may, refused: "status: Forbidden: KubeVela writes it"},
		"nor rewrites who did what":                {who: "ann", was: ran, is: with(ran, func(st *v2alpha1.OperationStatus) { st.Attempts[0].By = "eve" }), may: may, refused: "status: Forbidden"},
		"writing nothing new":                      {who: "ann", was: ran, is: ran},
		"a restart by one who may run it":          {who: "ann", was: ran, is: asks(ran, "restart", "ann"), may: may},
		"a restart by one who may not":             {who: "ann", was: ran, is: asks(ran, "restart", "ann"), refused: "ann may not invoke OperationTemplate vela-system/s3-backup"},
		"a restart of a cluster they may act on":   {who: "ann", was: ran, is: in("prod-eu", asks(ran, "restart", "ann")), may: onlyEU},
		"but not of one they may not":              {who: "ann", was: ran, is: in("local", asks(ran, "restart", "ann")), may: onlyEU, refused: "ann may not operate on cluster local"},
		"nor of the whole run":                     {who: "ann", was: ran, is: asks(ran, "restart", "ann"), may: onlyEU, refused: "ann may not operate on cluster local"},
		"a cluster it does not run in":             {who: "ann", was: ran, is: in("prod-us", asks(ran, "restart", "ann")), may: allUS, refused: "does not run in cluster prod-us"},
		"nothing but a restart names a cluster":    {who: "ann", was: ran, is: in("local", asks(ran, "terminate", "ann")), may: may, refused: "only a restart may name a cluster"},
		"a request the mutating webhook never saw": {who: "ann", was: ran, is: asks(ran, "restart", ""), may: may, refused: "did not record who asked"},
		"a restart for another": {who: "ann", was: ran, is: with(asks(ran, "restart", "ann"), func(st *v2alpha1.OperationStatus) { st.Request.Invoker.User = "bob" }), may: may,
			refused: "did not record who the restarted run goes on for"},
		"a restart for nobody": {who: "ann", was: ran, is: with(asks(ran, "restart", "ann"), func(st *v2alpha1.OperationStatus) { st.Request.Invoker = nil }), may: may,
			refused: "did not record who the restarted run goes on for"},
		"a terminate for somebody": {who: "ann", was: suspended, is: with(asks(suspended, "terminate", "ann"), func(st *v2alpha1.OperationStatus) {
			st.Request.Invoker = &v2alpha1.OperationInvoker{User: "ann"}
		}), may: may, refused: "did not record who the restarted run goes on for"},
		"nor says who it goes on for": {who: "bob", was: held, is: with(held, func(st *v2alpha1.OperationStatus) {
			st.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: v2alpha1.OperationInvoker{User: "bob"}}
		}), may: both, refused: "status: Forbidden"},
		"a request in another's name":             {who: "ann", was: ran, is: asks(ran, "restart", "bob"), may: may, refused: "did not record who asked"},
		"what the phase does not allow":           {who: "ann", was: ran, is: asks(ran, "resume", "ann"), may: may, refused: "only a Suspended one can be resumed"},
		"and one who may not run it is not told":  {who: "ann", was: ran, is: asks(ran, "resume", "ann"), refused: "may not invoke"},
		"a second request waits":                  {who: "ann", was: asks(suspended, "restart", "bob"), is: asks(suspended, "resume", "ann"), may: may, refused: "bob asked to restart and KubeVela has not done it yet"},
		"but a terminate goes ahead of it":        {who: "ann", was: asks(suspended, "resume", "bob"), is: asks(suspended, "terminate", "ann"), may: may},
		"a terminate is not taken back":           {who: "ann", was: asks(suspended, "terminate", "bob"), is: asks(suspended, "resume", "ann"), may: may, refused: "bob asked to terminate"},
		"an approval by one who may only approve": {who: "bob", was: held, is: asks(held, "approve", "bob"), may: approver},
		"an approval by one who may only run it":  {who: "bob", was: held, is: asks(held, "approve", "bob"), may: may, refused: "bob may not approve OperationTemplate vela-system/s3-backup"},
		"an approval by whoever created it":       {who: "ann", was: held, is: asks(held, "approve", "ann"), may: approver, refused: "somebody else must approve it"},
		"an approver may not resume it":           {who: "bob", was: held, is: asks(held, "resume", "bob"), may: approver, refused: "bob may not invoke"},
		"nor lower how many it needs":             {who: "bob", was: held, is: with(held, func(st *v2alpha1.OperationStatus) { st.Approval.Needed = 0 }), may: both, refused: "status: Forbidden"},
		"nor say it waits for nothing":            {who: "bob", was: held, is: with(held, func(st *v2alpha1.OperationStatus) { st.Approval = nil }), may: both, refused: "status: Forbidden"},
		"nor choose who it runs as":               {who: "bob", was: held, is: with(held, func(st *v2alpha1.OperationStatus) { st.Resolved = &v2alpha1.OperationResolved{RunAs: "system:admin"} }), may: both, refused: "status: Forbidden"},
		"nor change the template it took":         {who: "bob", was: held, is: with(held, func(st *v2alpha1.OperationStatus) { st.Template.Name = "other" }), may: both, refused: "status: Forbidden"},
		"nor approve in another's name":           {who: "bob", was: held, is: asks(held, "approve", "carol"), may: both, refused: "did not record who asked"},
		"nor write the approval by hand": {who: "bob", was: held, is: with(held, func(st *v2alpha1.OperationStatus) {
			st.Approval.Approvals = []v2alpha1.OperationApprovalGiven{{By: "bob"}}
		}), may: approver, refused: "status: Forbidden"},
		"nor cleared": {who: "bob", was: asks(suspended, "terminate", "bob"), is: suspended, may: may, refused: "KubeVela clears it"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := (&Validator{Client: c, Live: c, Decider: &grants{allow: tc.may}, Self: &Self{name: vela}}).Handle(context.Background(), statusWrite(tc.who, tc.was, tc.is))
			if tc.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, tc.refused)
			if tc.may == nil {
				require.NotContains(t, resp.Result.Message, "Failed")
			}
		})
	}
	done := with(ran, func(st *v2alpha1.OperationStatus) {
		st.Phase, st.Workflows[1].Phase = v2alpha1.OperationPhaseFailed, workflowv1alpha1.WorkflowStateSucceeded
	})
	resp := (&Validator{Client: c, Live: c, Decider: &grants{allow: may}, Self: &Self{name: vela}}).Handle(context.Background(), statusWrite("ann", done, asks(done, "restart", "ann")))
	require.Contains(t, resp.Result.Message, "needs force")
	require.Equal(t, []metav1.StatusCause{{Type: oamoperation.CauseSucceeded, Field: "status.workflows[prod-eu]", Message: "it has Succeeded"}}, resp.Result.Details.Causes)
}

func TestWhoeverStartsAnOperationIsToldItWillWait(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	account := oamoperation.DefaultServiceAccount
	t.Cleanup(func() { oamoperation.DefaultServiceAccount = account })
	oamoperation.DefaultServiceAccount = "vela-operations"
	rules := []v2alpha1.OperationApprovalRule{{When: "$(context.cluster == 'west')", Count: ptr.To(int32(2))}}
	for _, tc := range []struct {
		approval *v2alpha1.OperationApproval
		warned   []string
	}{
		{},
		{approval: &v2alpha1.OperationApproval{Before: "drop"}, warned: []string{"this Operation will wait before drop until approved by 1 other than alice"}},
		{approval: &v2alpha1.OperationApproval{Rules: rules}, warned: []string{"this Operation may wait before drop until approved by up to 2 other than alice"}},
	} {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "wipe"}}
		tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeNone
		tmpl.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "drop", Type: "suspend",
			Meta: &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactIrreversible}}}}
		tmpl.Spec.Approval = tc.approval
		c := fake.NewClientBuilder().WithScheme(s).WithObjects(tmpl).Build()
		resp := (&Validator{Client: c, Decider: everything{}}).Handle(context.Background(), request(map[string]interface{}{"template": "wipe"}))
		require.True(t, resp.Allowed, resp.Result)
		require.Equal(t, tc.warned, resp.Warnings)
	}
}

func TestWhoeverStartsAnOperationIsToldWhatItWaitsFor(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	account := oamoperation.DefaultServiceAccount
	t.Cleanup(func() { oamoperation.DefaultServiceAccount = account })
	oamoperation.DefaultServiceAccount = "vela-operations"
	on := func(name, app string, phase v2alpha1.OperationPhase) *v2alpha1.Operation {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: name}}
		op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app}
		op.Spec.Clusters = []string{"local"}
		op.Status.Phase = phase
		return op
	}
	overlapping := on("beside", "payments", v2alpha1.OperationPhaseRunning)
	overlapping.Status.Template = &v2alpha1.OperationTemplateSnapshot{Spec: v2alpha1.OperationTemplateSpec{Concurrency: v2alpha1.OperationConcurrencyAllow}}
	away := on("away", "payments", v2alpha1.OperationPhaseRunning)
	away.Spec.Clusters = []string{"prod-eu"}
	for concurrency, want := range map[v2alpha1.OperationConcurrency][]string{
		v2alpha1.OperationConcurrencyWait:  {"this Operation will wait for busy, which has the same target"},
		v2alpha1.OperationConcurrencyAllow: nil,
	} {
		tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "wipe"}}
		tmpl.Spec.Attach.Scope, tmpl.Spec.Concurrency = v2alpha1.OperationAttachScopeApplication, concurrency
		c := fake.NewClientBuilder().WithScheme(s).WithObjects(tmpl, payments(), dispatched("local"), overlapping, away, on("busy", "payments", v2alpha1.OperationPhaseRunning),
			on("done", "payments", v2alpha1.OperationPhaseSucceeded), on("elsewhere", "other", v2alpha1.OperationPhaseRunning)).Build()
		resp := (&Validator{Client: c, Decider: everything{}}).Handle(context.Background(), request(map[string]interface{}{"template": "wipe",
			"target": map[string]interface{}{"kind": "Application", "name": payments().Name}}))
		require.True(t, resp.Allowed, resp.Result)
		require.Equal(t, want, resp.Warnings, concurrency)
	}
}

func TestARequestIsStampedWithWhoeverMadeIt(t *testing.T) {
	was := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed}
	stamp := func(who string, asked v2alpha1.OperationRequest) admission.Response {
		is := *was.DeepCopy()
		is.Request = &asked
		return Stamper{Self: &Self{name: vela}}.Handle(context.Background(), statusWrite(who, was, is))
	}
	old := metav1.Unix(0, 0)
	resp := stamp("ann", v2alpha1.OperationRequest{Action: "restart", Cluster: "prod-eu", Step: "a", Force: true, Only: true, RefreshInputs: true, Time: &old})
	require.True(t, resp.Allowed)
	got := map[string]interface{}{}
	for _, p := range resp.Patches {
		got[p.Path] = p.Value
	}
	require.Equal(t, "ann", got["/status/request/by"])
	require.NotEmpty(t, got["/status/request/time"], "the time given is not believed")
	require.Equal(t, map[string]interface{}{"user": "ann"}, got["/status/request/invoker"])
	require.Len(t, got, 3)
	resp = stamp("ann", v2alpha1.OperationRequest{Action: "restart", Invoker: &v2alpha1.OperationInvoker{User: "bob"}})
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "status.request.invoker: Forbidden")
	require.True(t, stamp("ann", v2alpha1.OperationRequest{Action: "restart", Invoker: &v2alpha1.OperationInvoker{User: "ann"}}).Allowed, "the webhook may be called again on what it wrote")

	resp = stamp("ann", v2alpha1.OperationRequest{Action: "restart", By: "bob"})
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "status.request.by")

	require.Empty(t, stamp(vela, v2alpha1.OperationRequest{Action: "restart"}).Patches)
}

// Audit lets through who may not approve, never an approval of one's own or one written by hand.
func TestAuditOnlyWarnsOfAMissingApproveGrant(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeAudit
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	require.NoError(t, configv1alpha1.AddToScheme(s))
	hub := fake.NewClientBuilder().WithScheme(s).Build()
	v := &Validator{Client: hub, Live: hub, Decider: &grants{allow: map[string]bool{}}, Self: &Self{name: vela}}
	now := metav1.Now().Rfc3339Copy()
	held := v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local"}},
		Template: &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: "s3-backup"},
		Approval: &v2alpha1.OperationApprovalStatus{WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "local", Step: "wipe"}}, Needed: 1, RestartedBy: "carol"}}
	approves := func(who string) admission.Response {
		is := *held.DeepCopy()
		is.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionApprove, By: who, Time: &now}
		return v.Handle(context.Background(), statusWrite(who, held, is))
	}
	resp := approves("bob")
	require.True(t, resp.Allowed, resp.Result)
	require.Len(t, resp.Warnings, 1)
	require.Contains(t, resp.Warnings[0], "bob may not approve")
	for _, who := range []string{"ann", "carol"} {
		resp = approves(who)
		require.False(t, resp.Allowed, who)
		require.Contains(t, resp.Result.Message, "somebody else must approve it")
	}
	forged := *held.DeepCopy()
	forged.Approval.Approvals = []v2alpha1.OperationApprovalGiven{{By: "bob"}}
	require.False(t, v.Handle(context.Background(), statusWrite("bob", held, forged)).Allowed)
}

func TestAFailedMigrationIsRestartedByWhoeverOperatesTheApplication(t *testing.T) {
	enforced(t)
	mover := scoped("to-postgres", v2alpha1.OperationAttachScopeComponent, dispatches("backup", ""))
	mover.Spec.Workflow.Steps[0].Meta = &oamv1alpha1.WorkflowStepMeta{Impact: oamv1alpha1.StepImpactIrreversible}
	guarded := scoped("backup", v2alpha1.OperationAttachScopeComponent)
	guarded.Spec.RequireDirectGrant = true
	was := above("move")
	was.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}
	was.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: taken(mover), ChildTemplates: []v2alpha1.OperationTemplateSnapshot{*taken(guarded)}}
	hub := childHub(t)
	ask := func(migrates bool, may ...string) string {
		was := was.DeepCopy()
		if migrates {
			was.Spec.Migration = &v2alpha1.OperationMove{From: "mysql", To: "postgres", Revision: "payments-v1", ChangedBy: "ann"}
		}
		is, now := was.DeepCopy(), metav1.Now().Rfc3339Copy()
		is.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, By: "ann", Time: &now, Force: true,
			Invoker: &v2alpha1.OperationInvoker{User: "ann", Groups: []string{"payments-oncall"}}}
		req := created("ann", is)
		req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created("ann", was).Object
		allow := map[string]bool{}
		for _, m := range may {
			allow[m+" in payments-prod"] = true
		}
		resp := (&Validator{Client: hub, Live: hub, Decider: &grants{allow: allow}, Self: &Self{name: vela}}).Handle(context.Background(), req)
		if resp.Allowed {
			return ""
		}
		return resp.Result.Message
	}
	const app, cluster = "operate applications/payments", "operate virtualclusters/local"
	require.Empty(t, ask(true, app, cluster))
	require.Contains(t, ask(true, cluster), "ann may not operate on Application payments")
	defer func() {
		rolled := &v1beta1.Application{}
		require.NoError(t, hub.Get(context.Background(), client.ObjectKey{Namespace: "payments-prod", Name: "payments"}, rolled))
		rolled.Status.LatestRevision = &common.Revision{Name: "payments-v3"}
		require.NoError(t, hub.Update(context.Background(), rolled))
		require.Empty(t, ask(true, app, cluster), "a revision that is not there is no reason to refuse")
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: "payments-v3"}}
		rev.Spec.Application.Spec.Components = []common.ApplicationComponent{{Name: "db", Type: "mysql"}}
		require.NoError(t, hub.Create(context.Background(), rev))
		require.Contains(t, ask(true, app, cluster), "db is no longer to be migrated to postgres: Application payments has it as mysql")
	}()
	require.Contains(t, ask(true, app), "ann may not operate on cluster local")
	require.Contains(t, ask(false, app, cluster), "ann may not invoke OperationTemplate")
	require.Contains(t, ask(false, app, cluster, "invoke operationtemplates/vela-system.to-postgres"), "may not operate-irreversible")
	require.Contains(t, ask(false, app, cluster, "invoke operationtemplates/vela-system.to-postgres", "operate-irreversible applications/payments"), "takes a grant of its own")
}

func TestASkipTakesAGrantOfItsOwn(t *testing.T) {
	enforced(t)
	mover := scoped("to-postgres", v2alpha1.OperationAttachScopeComponent)
	was := above("move")
	was.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}
	was.Spec.Migration = &v2alpha1.OperationMove{From: "mysql", To: "postgres", Revision: "payments-v1", ChangedBy: "ann"}
	was.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: taken(mover)}
	is, now := was.DeepCopy(), metav1.Now().Rfc3339Copy()
	is.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSkip, By: "ann", Time: &now}
	ask := func(may ...string) string {
		req := created("ann", is)
		req.Operation, req.SubResource, req.OldObject = admissionv1.Update, "status", created("ann", was).Object
		allow := map[string]bool{}
		for _, m := range may {
			allow[m+" in payments-prod"] = true
		}
		hub := childHub(t)
		resp := (&Validator{Client: hub, Live: hub, Decider: &grants{allow: allow}, Self: &Self{name: vela}}).Handle(context.Background(), req)
		if resp.Allowed {
			return ""
		}
		return resp.Result.Message
	}
	const tmpl = "operationtemplates/vela-system.to-postgres"
	require.Contains(t, ask("operate applications/payments", "operate virtualclusters/local", "invoke "+tmpl, "approve "+tmpl), "ann may not skip OperationTemplate vela-system/to-postgres")
	require.Empty(t, ask("skip "+tmpl), "whoever it is for: a platform admin answers for it, whether or not they may operate the Application")
}

// Where the steps would act as whoever restarts it, they must hold what the template requires, as whoever creates one must.
func TestWhoeverRestartsAnOperationThatRunsAsThemMustHoldWhatItRequires(t *testing.T) {
	enforced(t)
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateOperation, true)
	hub := interceptor.NewClient(childHub(t).(client.WithWatch), interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, obj client.Object, _ ...client.CreateOption) error {
			r := obj.(*authzv1.SubjectAccessReview)
			r.Status.Allowed = r.Spec.User == "bob"
			return nil
		}})
	for _, tc := range []struct {
		who, refused string
		runAs        v2alpha1.OperationRunAs
	}{
		{who: "bob", runAs: v2alpha1.OperationRunAs{Mode: v2alpha1.OperationRunAsInvoker}},
		{who: "carol", runAs: v2alpha1.OperationRunAs{Mode: v2alpha1.OperationRunAsInvoker}, refused: "operation run would go on as carol, which may not in payments-prod: get secrets"},
		{who: "carol", runAs: v2alpha1.OperationRunAs{ServiceAccountName: "db-admin"}},
	} {
		was := above("run")
		tc.runAs.Requires = []v2alpha1.OperationAccess{{APIGroups: []string{""}, Resources: []string{"secrets"}, Verbs: []string{"get"}}}
		was.Status.Phase, was.Status.Template.Spec.RunAs = v2alpha1.OperationPhaseFailed, &tc.runAs
		is, now := was.DeepCopy(), metav1.Now().Rfc3339Copy()
		req := created(tc.who, was)
		is.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, By: tc.who, Time: &now, Force: true,
			Invoker: &v2alpha1.OperationInvoker{User: tc.who, Groups: req.UserInfo.Groups}}
		req.Operation, req.SubResource, req.OldObject, req.Object = admissionv1.Update, "status", req.Object, created(tc.who, is).Object
		resp := (&Validator{Client: hub, Live: hub, Decider: everything{}, Self: &Self{name: vela}}).Handle(context.Background(), req)
		require.Equal(t, tc.refused == "", resp.Allowed, "%+v", resp.Result)
		if tc.refused != "" {
			require.Contains(t, resp.Result.Message, tc.refused)
		}
	}
}
