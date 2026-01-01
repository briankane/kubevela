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

package planerequest

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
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

func request(t *testing.T, who, resource string, was, is any) admission.Request {
	t.Helper()
	raw := func(o any) runtime.RawExtension {
		out, err := json.Marshal(o)
		require.NoError(t, err)
		return runtime.RawExtension{Raw: out}
	}
	return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: admissionv1.Update, SubResource: "status",
		Resource: metav1.GroupVersionResource{Group: v1beta1.Group, Version: "v1beta1", Resource: resource},
		UserInfo: authnv1.UserInfo{Username: who}, Object: raw(is), OldObject: raw(was)}}
}

func run(ws *common.WorkflowStatus) *v1beta1.SpokeClusterPlaneRun {
	r := &v1beta1.SpokeClusterPlaneRun{Name: "r", Version: "p1"}
	r.Status.Workflow = ws
	return r
}

func suspended() *common.WorkflowStatus {
	return &common.WorkflowStatus{AppRevision: "p1", Suspend: true, Steps: []workflowv1alpha1.WorkflowStepStatus{
		{StepStatus: workflowv1alpha1.StepStatus{Name: "approve", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}}}}
}

func cluster(change func(s *v1beta1.SpokeClusterStatus)) *v1beta1.SpokeCluster {
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu"}, Status: v1beta1.SpokeClusterStatus{Planes: []v1beta1.SpokeClusterPlane{
		{Name: "net", Run: run(suspended())}, {Name: "over", Run: run(&common.WorkflowStatus{AppRevision: "p1", Finished: true})}, {Name: "waits"}, {Name: "behind", Run: run(&common.WorkflowStatus{AppRevision: "p0"})}}}}
	if change != nil {
		change(&sc.Status)
	}
	return sc
}

func ask(action v1beta1.ClusterPlaneAction, plane, step, by string) *v1beta1.ClusterPlaneRequest {
	return &v1beta1.ClusterPlaneRequest{Action: action, Plane: plane, Step: step, By: by, Time: &metav1.Time{Time: time.Unix(1, 0)}}
}

func TestARequestIsStampedWithWhoeverMadeIt(t *testing.T) {
	stamp := func(who, as string) admission.Response {
		return Stamper{Self: self()}.Handle(context.Background(), request(t, who, "spokeclusters", cluster(nil),
			cluster(func(s *v1beta1.SpokeClusterStatus) {
				s.PlaneRequest = &v1beta1.ClusterPlaneRequest{Action: v1beta1.ClusterPlaneResume, Plane: "net", By: as}
			})))
	}
	resp := stamp("bob", "")
	require.True(t, resp.Allowed)
	got := map[string]any{}
	for _, p := range resp.Patches {
		got[p.Path] = p.Value
	}
	require.Equal(t, "bob", got["/status/planeRequest/by"])
	require.NotEmpty(t, got["/status/planeRequest/time"])
	require.False(t, stamp("bob", "ann").Allowed)
	require.Empty(t, stamp(kubevela, "ann").Patches)
}

func TestWhoeverIsBehindARoleIsRecorded(t *testing.T) {
	const operator = "system:serviceaccount:ops:vela-role-operator"
	ctx, scheme := context.Background(), runtime.NewScheme()
	require.NoError(t, accessv1alpha1.AddToScheme(scheme))
	hub := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&accessv1alpha1.AccessSession{
		ObjectMeta: metav1.ObjectMeta{Namespace: "ops", Name: "s", Annotations: map[string]string{sessions.AnnotationUser: "bea"}},
		Spec:       accessv1alpha1.AccessSessionSpec{Role: "operator"}, Status: accessv1alpha1.AccessSessionStatus{CredentialID: "JTI=1"}}).Build()
	stamp, check := Stamper{Self: self(), Reader: hub}, Validator{Self: self(), Reader: hub}
	asked := func(by, person string) admission.Request {
		r := ask(v1beta1.ClusterPlaneTerminate, "net", "", by)
		r.Person = person
		req := request(t, operator, "spokeclusters", cluster(nil), cluster(func(s *v1beta1.SpokeClusterStatus) { s.PlaneRequest = r }))
		req.UserInfo.Extra = map[string]authnv1.ExtraValue{"authentication.kubernetes.io/credential-id": {"JTI=1"}}
		return req
	}
	got := map[string]any{}
	for _, p := range stamp.Handle(ctx, asked("", "")).Patches {
		got[p.Path] = p.Value
	}
	require.Equal(t, "bea", got["/status/planeRequest/person"])
	require.Contains(t, stamp.Handle(ctx, asked("", "ann")).Result.Message, "status.planeRequest.person: Forbidden")
	require.True(t, check.Handle(ctx, asked(operator, "bea")).Allowed)
	require.Contains(t, check.Handle(ctx, asked(operator, "ann")).Result.Message, "did not record who asked")
}

func TestOnlyKubeVelaWritesTheStatusBeyondARequest(t *testing.T) {
	const resume, restart, end = v1beta1.ClusterPlaneResume, v1beta1.ClusterPlaneRestart, v1beta1.ClusterPlaneTerminate
	for name, tc := range map[string]struct {
		who      string
		was, now *v1beta1.ClusterPlaneRequest
		other    bool
		why      string
	}{
		"KubeVela":                     {who: kubevela, other: true},
		"a plane":                      {who: "bob", other: true, why: "written by KubeVela"},
		"a plane beside a request":     {who: "bob", now: ask(end, "net", "", "bob"), other: true, why: "written by KubeVela"},
		"nothing":                      {who: "bob"},
		"resume":                       {who: "bob", now: ask(resume, "net", "", "bob")},
		"resume a step":                {who: "bob", now: ask(resume, "net", "approve", "bob")},
		"resume another step":          {who: "bob", now: ask(resume, "net", "x", "bob"), why: "step x of plane net does not wait"},
		"resume one that is over":      {who: "bob", now: ask(resume, "over", "", "bob"), why: "plane over does not wait"},
		"restart one that is over":     {who: "bob", now: ask(restart, "over", "", "bob")},
		"restart a step":               {who: "bob", now: ask(restart, "net", "approve", "bob"), why: "step is only for Resume"},
		"terminate":                    {who: "bob", now: ask(end, "net", "", "bob")},
		"terminate one that is over":   {who: "bob", now: ask(end, "over", "", "bob"), why: "has ended"},
		"one that has not started":     {who: "bob", now: ask(restart, "waits", "", "bob"), why: "has not started"},
		"one whose version has not":    {who: "bob", now: ask(restart, "behind", "", "bob"), why: "has not started"},
		"no action":                    {who: "bob", now: ask("Skip", "net", "", "bob"), why: "action must be"},
		"one that is not there":        {who: "bob", now: ask(restart, "x", "", "bob"), why: "not on eu"},
		"in another's name":            {who: "bob", now: ask(end, "net", "", "ann"), why: "did not record who asked"},
		"clearing":                     {who: "bob", was: ask(end, "net", "", "ann"), why: "clears it once done"},
		"over another":                 {who: "bob", was: ask(restart, "net", "", "ann"), now: ask(resume, "net", "", "bob"), why: "ann asked for Restart"},
		"terminate over another":       {who: "bob", was: ask(restart, "net", "", "ann"), now: ask(end, "net", "", "bob")},
		"terminate over another plane": {who: "bob", was: ask(restart, "over", "", "ann"), now: ask(end, "net", "", "bob"), why: "ann asked for Restart"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := Validator{Self: self()}.Handle(context.Background(), request(t, tc.who, "spokeclusters",
				cluster(func(s *v1beta1.SpokeClusterStatus) { s.PlaneRequest = tc.was }),
				cluster(func(s *v1beta1.SpokeClusterStatus) {
					s.PlaneRequest = tc.now
					if tc.other {
						s.Planes[0].Run = nil
					}
				})))
			require.Equal(t, tc.why == "", resp.Allowed, resp.Result)
			if tc.why != "" {
				require.Contains(t, resp.Result.Message, tc.why)
			}
		})
	}
}

func TestSharedInfrastructureHasOnePlane(t *testing.T) {
	shared := func(r *v1beta1.ClusterPlaneRequest) *v1beta1.SharedInfrastructure {
		return &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Name: "vpc"}, Status: v1beta1.SharedInfrastructureStatus{Run: run(suspended()), PlaneRequest: r}}
	}
	handle := func(r *v1beta1.ClusterPlaneRequest) admission.Response {
		return Validator{Self: self()}.Handle(context.Background(), request(t, "bob", "sharedinfrastructures", shared(nil), shared(r)))
	}
	require.True(t, handle(ask(v1beta1.ClusterPlaneResume, "", "", "bob")).Allowed)
	require.Contains(t, handle(ask(v1beta1.ClusterPlaneResume, "x", "", "bob")).Result.Message, "leave plane out")
}
