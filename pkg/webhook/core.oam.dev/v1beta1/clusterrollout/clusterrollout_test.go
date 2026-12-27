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

package clusterrollout

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	jsonpatch "gomodules.xyz/jsonpatch/v2"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

const kubevela = "system:serviceaccount:vela-system:kubevela"

func self() *operation.Self {
	return &operation.Self{Client: fake.NewClientBuilder().WithInterceptorFuncs(interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, o client.Object, _ ...client.CreateOption) error {
			o.(*authnv1.SelfSubjectReview).Status.UserInfo.Username = kubevela
			return nil
		}}).Build()}
}

func request(t *testing.T, who string, op admissionv1.Operation, sub string, was, is *v1beta1.ClusterRollout) admission.Request {
	t.Helper()
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: op, SubResource: sub, UserInfo: authnv1.UserInfo{Username: who, Groups: []string{"platform"}}}}
	raw := func(ro *v1beta1.ClusterRollout) runtime.RawExtension {
		out, err := json.Marshal(ro)
		require.NoError(t, err)
		return runtime.RawExtension{Raw: out}
	}
	req.Object = raw(is)
	if was != nil {
		req.OldObject = raw(was)
	}
	return req
}

// values are what the patches of resp add, by path.
func values(resp admission.Response) map[string]jsonpatch.Operation {
	out := map[string]jsonpatch.Operation{}
	for _, p := range resp.Patches {
		out[p.Path] = p
	}
	return out
}

func rollout(change ...func(ro *v1beta1.ClusterRollout)) *v1beta1.ClusterRollout {
	ro := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "r"}, Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "standard"}}}
	for _, c := range change {
		c(ro)
	}
	return ro
}

func by(user string, groups ...string) func(ro *v1beta1.ClusterRollout) {
	return func(ro *v1beta1.ClusterRollout) {
		ro.Spec.Invoker = &v1beta1.ClusterRolloutInvoker{User: user, Groups: groups}
	}
}

func TestTheInvokerIsWhoeverCreatedIt(t *testing.T) {
	ctx := context.Background()
	resp := Stamper{Self: self()}.Handle(ctx, request(t, "ann", admissionv1.Create, "", nil, rollout()))
	require.True(t, resp.Allowed)
	require.Len(t, resp.Patches, 1)
	require.Equal(t, map[string]any{"user": "ann", "groups": []any{"platform"}}, values(resp)["/spec/invoker"].Value)
	resp = Stamper{Self: self()}.Handle(ctx, request(t, "ann", admissionv1.Update, "", rollout(), rollout()))
	require.True(t, resp.Allowed)
	require.Empty(t, resp.Patches, "it is recorded once")

	for name, tc := range map[string]struct {
		who string
		ro  *v1beta1.ClusterRollout
		ok  bool
	}{
		"theirs":              {"ann", rollout(by("ann", "platform")), true},
		"somebody else's":     {"bob", rollout(by("ann", "platform")), false},
		"a group they lack":   {"ann", rollout(by("ann", "platform", "system:masters")), false},
		"nobody's":            {"ann", rollout(), false},
		"KubeVela for others": {kubevela, rollout(by("ann", "platform")), false},
	} {
		t.Run(name, func(t *testing.T) {
			stamped := Stamper{Self: self()}.Handle(ctx, request(t, tc.who, admissionv1.Create, "", nil, tc.ro))
			require.True(t, stamped.Allowed)
			require.Equal(t, tc.ro.Spec.Invoker == nil, len(stamped.Patches) > 0, "a name they gave is refused, not replaced")
			resp := Validator{Self: self(), Reader: hub(t)}.Handle(ctx, request(t, tc.who, admissionv1.Create, "", nil, tc.ro))
			require.Equal(t, tc.ok, resp.Allowed)
			if !tc.ok {
				require.Contains(t, resp.Result.Message, "spec.invoker: Forbidden: set by KubeVela from the request ("+tc.who+")")
			}
		})
	}
	resp = Validator{Self: self(), Reader: hub(t)}.Handle(ctx, request(t, "ann", admissionv1.Create, "", nil, rollout(by("ann", "platform"), func(ro *v1beta1.ClusterRollout) {
		ro.Spec.ClusterSelector = &metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "tier", Operator: "Near"}}}
	})))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "spec.clusterSelector: Invalid value")
}

func TestOnlyPausedChanges(t *testing.T) {
	was := rollout(by("ann"))
	for name, tc := range map[string]struct {
		change func(ro *v1beta1.ClusterRollout)
		ok     bool
	}{
		"paused":       {func(ro *v1beta1.ClusterRollout) { ro.Spec.Paused = true }, true},
		"its labels":   {func(ro *v1beta1.ClusterRollout) { ro.Labels = map[string]string{"a": "b"} }, true},
		"the invoker":  {by("bob"), false},
		"the revision": {func(ro *v1beta1.ClusterRollout) { ro.Spec.TargetBlueprint.Revision = "standard-v1.0.0" }, false},
		"the steps":    {func(ro *v1beta1.ClusterRollout) { ro.Spec.Workflow = &v1beta1.ClusterRolloutWorkflow{} }, false},
	} {
		resp := Validator{Self: self(), Reader: hub(t)}.Handle(context.Background(), request(t, kubevela, admissionv1.Update, "", was, rollout(by("ann"), tc.change)))
		require.Equal(t, tc.ok, resp.Allowed, name)
	}
}

func TestARequestIsStampedWithWhoeverMadeIt(t *testing.T) {
	ask := func(who, as string, was *v1beta1.ClusterRolloutRequest) admission.Response {
		return Stamper{Self: self()}.Handle(context.Background(), request(t, who, admissionv1.Update, "status",
			rollout(func(ro *v1beta1.ClusterRollout) { ro.Status.Request = was }),
			rollout(func(ro *v1beta1.ClusterRollout) {
				ro.Status.Request = &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume, Step: "approve", By: as}
			})))
	}
	for _, as := range []string{"", "bob"} {
		resp := ask("bob", as, nil)
		require.True(t, resp.Allowed)
		got := values(resp)
		require.NotEmpty(t, got["/status/request/time"].Value)
		if as == "" {
			require.Equal(t, "bob", got["/status/request/by"].Value)
		}
	}
	resp := ask("bob", "ann", nil)
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "from the request (bob)")
	require.Empty(t, ask(kubevela, "ann", nil).Patches, "KubeVela writes back what it read")
	pending := &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume, Step: "approve", By: "ann"}
	resp = ask("bob", "ann", pending)
	require.True(t, resp.Allowed, "one that was there is not theirs")
	require.Empty(t, resp.Patches)
}

const operator = "system:serviceaccount:ops:vela-role-operator"

// inRole is req made in the operator role, in the session credential belongs to.
func inRole(req admission.Request, credential string) admission.Request {
	req.UserInfo.Username, req.UserInfo.Extra = operator, map[string]authnv1.ExtraValue{"authentication.kubernetes.io/credential-id": {credential}}
	return req
}

func TestWhoeverIsBehindARoleIsRecorded(t *testing.T) {
	ctx, at := context.Background(), &metav1.Time{Time: time.Now().Truncate(time.Second)}
	stamp, check := Stamper{Self: self(), Reader: hub(t)}, Validator{Self: self(), Reader: hub(t)}
	created := func(credential string, ro *v1beta1.ClusterRollout) admission.Request {
		return inRole(request(t, "", admissionv1.Create, "", nil, ro), credential)
	}
	for credential, want := range map[string]map[string]any{
		"JTI=1": {"user": operator, "person": "bea", "groups": []any{"platform"}},
		"JTI=9": {"user": operator, "groups": []any{"platform"}},
	} {
		require.Equal(t, want, values(stamp.Handle(ctx, created(credential, rollout())))["/spec/invoker"].Value, credential)
	}
	started := func(person string) *v1beta1.ClusterRollout {
		return rollout(by(operator, "platform"), func(ro *v1beta1.ClusterRollout) { ro.Spec.Invoker.Person = person })
	}
	require.True(t, check.Handle(ctx, created("JTI=1", started("bea"))).Allowed)
	for _, person := range []string{"", "ann"} {
		require.Contains(t, check.Handle(ctx, created("JTI=1", started(person))).Result.Message, "spec.invoker: Forbidden", person)
	}

	asked := func(r v1beta1.ClusterRolloutRequest) admission.Request {
		return inRole(request(t, "", admissionv1.Update, "status", rollout(), rollout(func(ro *v1beta1.ClusterRollout) { ro.Status.Request = &r })), "JTI=1")
	}
	end := v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutTerminate}
	require.Equal(t, "bea", values(stamp.Handle(ctx, asked(end)))["/status/request/person"].Value)
	end.By, end.Time, end.Person = operator, at, "bea"
	require.True(t, check.Handle(ctx, asked(end)).Allowed)
	end.Person = "ann"
	require.Contains(t, stamp.Handle(ctx, asked(end)).Result.Message, "status.request.person: Forbidden")
	require.Contains(t, check.Handle(ctx, asked(end)).Result.Message, "did not record who asked")
}

func TestOnlyKubeVelaWritesTheStatusBeyondARequest(t *testing.T) {
	now := &metav1.Time{Time: time.Now().Truncate(time.Second)}
	resume := func(step string) *v1beta1.ClusterRolloutRequest {
		return &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume, Step: step, By: "bob", Time: now}
	}
	end := &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutTerminate, By: "bob", Time: now}
	step := func(name string, phase workflowv1alpha1.WorkflowStepPhase) workflowv1alpha1.StepStatus {
		return workflowv1alpha1.StepStatus{Name: name, Phase: phase}
	}
	ws := &workflowv1alpha1.WorkflowRunStatus{Steps: []workflowv1alpha1.WorkflowStepStatus{
		{StepStatus: step("canary", workflowv1alpha1.WorkflowStepPhaseSucceeded)},
		{StepStatus: step("group", workflowv1alpha1.WorkflowStepPhaseRunning), SubStepsStatus: []workflowv1alpha1.StepStatus{step("approve", workflowv1alpha1.WorkflowStepPhaseSuspending)}},
	}}
	type status = v1beta1.ClusterRolloutStatus
	waiting := status{Phase: v1beta1.RolloutPaused, Workflow: ws}
	asking := func(s status, r *v1beta1.ClusterRolloutRequest) status {
		s.Request = r
		return s
	}
	for name, tc := range map[string]struct {
		who     string
		was, is status
		want    string
	}{
		"KubeVela":                  {kubevela, waiting, status{Phase: v1beta1.RolloutSucceeded}, ""},
		"a phase":                   {"bob", waiting, status{Phase: v1beta1.RolloutSucceeded, Workflow: ws}, "status: Forbidden: written by KubeVela"},
		"a phase beside a request":  {"bob", waiting, status{Phase: v1beta1.RolloutSucceeded, Workflow: ws, Request: end}, "status: Forbidden: written by KubeVela"},
		"nothing":                   {"bob", waiting, waiting, ""},
		"resume a step":             {"bob", waiting, asking(waiting, resume("approve")), ""},
		"resume whatever waits":     {"bob", waiting, asking(waiting, resume("")), ""},
		"resume one that does not":  {"bob", waiting, asking(waiting, resume("canary")), "step canary does not wait to be resumed"},
		"resume where nothing does": {"bob", status{}, asking(status{}, resume("")), "no step waits to be resumed"},
		"terminate":                 {"bob", status{}, asking(status{}, end), ""},
		"in another's name":         {"ann", waiting, asking(waiting, end), "did not record who asked"},
		"at no time":                {"bob", waiting, asking(waiting, &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutTerminate, By: "bob"}), "did not record who asked"},
		"one that is over":          {"bob", status{Phase: v1beta1.RolloutFailed}, asking(status{Phase: v1beta1.RolloutFailed}, end), "the rollout is over"},
		"take a request back":       {"bob", asking(waiting, end), waiting, "KubeVela clears it once done"},
		"terminate over a resume":   {"bob", asking(waiting, resume("approve")), asking(waiting, end), ""},
		"resume over a terminate":   {"bob", asking(waiting, end), asking(waiting, resume("approve")), "bob asked for Terminate and KubeVela has not done it yet"},
		"terminate twice":           {"ann", asking(waiting, end), asking(waiting, &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutTerminate, By: "ann", Time: now}), "bob asked for Terminate"},
		"another resume":            {"bob", asking(waiting, resume("approve")), asking(waiting, resume("")), "bob asked for Resume and KubeVela has not done it yet"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := Validator{Self: self(), Reader: hub(t)}.Handle(context.Background(), request(t, tc.who, admissionv1.Update, "status",
				rollout(func(ro *v1beta1.ClusterRollout) { ro.Status = tc.was }), rollout(func(ro *v1beta1.ClusterRollout) { ro.Status = tc.is })))
			require.Equal(t, tc.want == "", resp.Allowed, resp.Result)
			if tc.want != "" {
				require.Contains(t, resp.Result.Message, tc.want)
			}
		})
	}
}

// hub has a rollout of rollouts by ann, and db, which app requires at data ^1.0.
func hub(t *testing.T) client.Client {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, accessv1alpha1.AddToScheme(s))
	at := func(name string) metav1.ObjectMeta {
		return metav1.ObjectMeta{Namespace: "infra", Name: name, UID: types.UID(name)}
	}
	db := &v1beta1.SpokeCluster{ObjectMeta: at("db"), Spec: v1beta1.SpokeClusterSpec{BlueprintRef: &v1beta1.BlueprintReference{Name: "data"}},
		Status: v1beta1.SpokeClusterStatus{DispatchedRevision: "data-v1.0.0", AssignedBlueprint: &v1beta1.BlueprintReference{Name: "data", Revision: "data-v1.0.0"}}}
	db.Labels = map[string]string{"region": "eu"}
	app := &v1beta1.SpokeCluster{ObjectMeta: at("app"), Status: v1beta1.SpokeClusterStatus{DispatchedRevision: "standard-v1.0.0",
		Requirements: []v1beta1.SpokeClusterRequirement{{Name: "db", Revision: "standard-v1.0.0", Blueprint: "data", Version: "^1.0", Met: true, Clusters: []v1beta1.SpokeRequiredCluster{{Name: "db"}}}}}}
	parent := &v1beta1.ClusterRollout{ObjectMeta: at("all"), Spec: v1beta1.ClusterRolloutSpec{Invoker: &v1beta1.ClusterRolloutInvoker{User: "ann", Groups: []string{"platform"}}}}
	one := parent.DeepCopy()
	one.Name, one.UID, one.Status.Parent = "one", "one", &v1beta1.ClusterRolloutParent{Name: "all", UID: "all", Step: "s"}
	moves := parent.DeepCopy()
	moves.Name, moves.UID, moves.Spec.TargetBlueprint = "moves", "moves", &v1beta1.ClusterRolloutTarget{Name: "data"}
	return fake.NewClientBuilder().WithScheme(s).WithObjects(db, app, parent, one, moves,
		&accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "ops", Name: "s", Annotations: map[string]string{sessions.AnnotationUser: "bea"}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: "operator"}, Status: accessv1alpha1.AccessSessionStatus{CredentialID: "JTI=1"}},
		&v1beta1.ClusterBlueprint{ObjectMeta: at("data"), Status: v1alpha1.PublishedStatus{LatestRevision: "data-v2.0.0"}}).Build()
}

func ownedBy(uid string) func(ro *v1beta1.ClusterRollout) {
	return func(ro *v1beta1.ClusterRollout) {
		ro.OwnerReferences = []metav1.OwnerReference{{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: "ClusterRollout", Name: "all", UID: types.UID(uid)}}
	}
}

func named(owner string) func(ro *v1beta1.ClusterRollout) {
	return func(ro *v1beta1.ClusterRollout) { ro.OwnerReferences[0].Name = owner }
}

func TestOnlyKubeVelaStartsOneForAnother(t *testing.T) {
	for name, tc := range map[string]struct {
		who string
		ro  *v1beta1.ClusterRollout
		why string
	}{
		"in the name of who created the other": {kubevela, rollout(ownedBy("all"), by("ann", "platform")), ""},
		"in somebody else's":                   {kubevela, rollout(ownedBy("all"), by("bob", "platform")), "spec.invoker: Forbidden"},
		"in nobody's":                          {kubevela, rollout(ownedBy("all")), "spec.invoker: Forbidden"},
		"for one that is gone":                 {kubevela, rollout(ownedBy("gone"), by("ann", "platform")), "spec.invoker: Forbidden"},
		"for one that was started":             {kubevela, rollout(ownedBy("one"), named("one"), by("ann", "platform")), "spec.invoker: Forbidden"},
		"for one that moves clusters itself":   {kubevela, rollout(ownedBy("moves"), named("moves"), by("ann", "platform")), "spec.invoker: Forbidden"},
		"by ann":                               {"ann", rollout(ownedBy("all"), by("ann", "platform")), "metadata.ownerReferences: Forbidden"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := Validator{Self: self(), Reader: hub(t)}.Handle(context.Background(), request(t, tc.who, admissionv1.Create, "", nil, tc.ro))
			require.Equal(t, tc.why == "", resp.Allowed, resp.Result)
			if tc.why != "" {
				require.Contains(t, resp.Result.Message, tc.why)
			}
		})
	}
	update := func(was, is *v1beta1.ClusterRollout) admission.Response {
		return Validator{Self: self(), Reader: hub(t)}.Handle(context.Background(), request(t, "ann", admissionv1.Update, "", was, is))
	}
	require.False(t, update(rollout(), rollout(ownedBy("all"))).Allowed)
	require.False(t, update(rollout(ownedBy("all")), rollout(ownedBy("other"))).Allowed)
	require.True(t, update(rollout(ownedBy("all")), rollout(ownedBy("all"))).Allowed)
	require.True(t, update(rollout(ownedBy("all")), rollout()).Allowed)
}

// What a step can do is found out as it runs, since any type may start a rollout or move clusters.
func TestAnyStepIsAdmitted(t *testing.T) {
	for _, target := range []*v1beta1.ClusterRolloutTarget{nil, {Name: "standard"}} {
		for _, step := range []string{v1beta1.RollClustersStepType, "start-cluster-rollout", "mine"} {
			ro := rollout(by("ann", "platform"), func(ro *v1beta1.ClusterRollout) {
				ro.Spec.TargetBlueprint = target
				ro.Spec.Workflow = &v1beta1.ClusterRolloutWorkflow{Steps: []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "s", Type: step}}}}
			})
			resp := Validator{Self: self(), Reader: hub(t)}.Handle(context.Background(), request(t, "ann", admissionv1.Create, "", nil, ro))
			require.True(t, resp.Allowed, resp.Result)
		}
	}
}

func TestWhatOthersRequireIsNotRolledAway(t *testing.T) {
	to := func(revision string, change ...func(ro *v1beta1.ClusterRollout)) *v1beta1.ClusterRollout {
		return rollout(append(change, by("ann", "platform"), func(ro *v1beta1.ClusterRollout) {
			ro.Spec.TargetBlueprint = &v1beta1.ClusterRolloutTarget{Name: "data", Revision: revision}
		})...)
	}
	in := func(region string) func(ro *v1beta1.ClusterRollout) {
		return func(ro *v1beta1.ClusterRollout) {
			ro.Spec.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"region": region}}
		}
	}
	for name, tc := range map[string]struct {
		ro *v1beta1.ClusterRollout
		ok bool
	}{
		"to the newest, out of range": {to(""), false},
		"to one out of range":         {to("data-v2.0.0"), false},
		"to one in range":             {to("data-v1.1.0"), true},
		"with the cluster picked":     {to("data-v2.0.0", in("eu")), false},
		"with others picked":          {to("data-v2.0.0", in("us")), true},
		"on purpose":                  {to("data-v2.0.0", func(ro *v1beta1.ClusterRollout) { ro.Spec.BreakRequirements = true }), true},
	} {
		t.Run(name, func(t *testing.T) {
			resp := Validator{Self: self(), Reader: hub(t)}.Handle(context.Background(), request(t, "ann", admissionv1.Create, "", nil, tc.ro))
			require.Equal(t, tc.ok, resp.Allowed, resp.Result)
			if !tc.ok {
				require.Contains(t, resp.Result.Message, "db, as app requires data ^1.0")
			}
		})
	}
}
