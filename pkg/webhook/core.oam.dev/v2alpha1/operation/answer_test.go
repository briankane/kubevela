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
	"fmt"
	"maps"
	"strings"
	"testing"

	jsonpatch "github.com/evanphx/json-patch/v5"
	"github.com/stretchr/testify/require"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
)

// admits is what the webhooks say to who making request of op, as the API server calls them.
func admits(t *testing.T, hub client.Client, decider access.Decider, who authnv1.UserInfo, op *v2alpha1.Operation, request v2alpha1.OperationRequest) admission.Response {
	t.Helper()
	is := op.DeepCopy()
	is.Status.Request = &request
	raw := func(op *v2alpha1.Operation) runtime.RawExtension {
		b, err := json.Marshal(op)
		require.NoError(t, err)
		return runtime.RawExtension{Raw: b}
	}
	req := statusWrite(who.Username, op.Status, is.Status)
	req.UserInfo, req.Object, req.OldObject = who, raw(is), raw(op)
	stamped := Stamper{Client: hub, Live: hub, Self: &Self{name: vela}}.Handle(context.Background(), req)
	if !stamped.Allowed {
		return stamped
	}
	made, err := json.Marshal(stamped.Patches)
	require.NoError(t, err)
	patch, err := jsonpatch.DecodePatch(made)
	require.NoError(t, err)
	req.Object.Raw, err = patch.Apply(req.Object.Raw)
	require.NoError(t, err)
	return (&Validator{Client: hub, Live: hub, Decider: decider, Self: &Self{name: vela}}).Handle(context.Background(), req)
}

func TestTheAnswerIsWhatTheWebhookSays(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, false)
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	require.NoError(t, configv1alpha1.AddToScheme(s))
	hub := fake.NewClientBuilder().WithScheme(s).WithObjects(template("vela-system", "s3-backup", "Irreversible")).Build()

	run := map[string]bool{"invoke operationtemplates/vela-system.s3-backup in payments-prod": true, "operate applications/payments in payments-prod": true,
		"operate virtualclusters/local in payments-prod": true, "operate virtualclusters/prod-eu in payments-prod": true}
	oneCluster := maps.Clone(run)
	delete(oneCluster, "operate virtualclusters/local in payments-prod")
	approve := map[string]bool{"approve operationtemplates/vela-system.s3-backup in payments-prod": true}
	all := maps.Clone(run)
	maps.Copy(all, approve)
	all["skip operationtemplates/vela-system.s3-backup in payments-prod"] = true

	in := func(phase v2alpha1.OperationPhase, change func(*v2alpha1.Operation)) *v2alpha1.Operation {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-prod", Name: "run"},
			Spec: v2alpha1.OperationSpec{Template: "s3-backup", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Clusters: []string{"local", "prod-eu"},
				Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "payments", Name: "db"}},
			Status: v2alpha1.OperationStatus{Phase: phase, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local"}, {Cluster: "prod-eu"}},
				Template: &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system", Name: "s3-backup"}}}
		if change != nil {
			change(op)
		}
		return op
	}
	ops := map[string]*v2alpha1.Operation{
		"running": in(v2alpha1.OperationPhaseRunning, nil),
		"failed":  in(v2alpha1.OperationPhaseFailed, nil),
		"failed in one": in(v2alpha1.OperationPhaseFailed, func(op *v2alpha1.Operation) {
			op.Status.Workflows[1].Phase = workflowv1alpha1.WorkflowStateSucceeded
		}),
		"succeeded": in(v2alpha1.OperationPhaseSucceeded, nil),
		"waiting": in(v2alpha1.OperationPhaseSuspended, func(op *v2alpha1.Operation) {
			op.Status.Approval = &v2alpha1.OperationApprovalStatus{WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "local", Step: "wipe"}}, Needed: 1}
		}),
		"asked to resume": in(v2alpha1.OperationPhaseSuspended, func(op *v2alpha1.Operation) {
			op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume, By: "carol"}
		}),
		"asked to terminate": in(v2alpha1.OperationPhaseSuspended, func(op *v2alpha1.Operation) {
			op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: "carol"}
		}),
		"of a template that has gone": in(v2alpha1.OperationPhasePending, func(op *v2alpha1.Operation) {
			op.Spec.Template, op.Status.Template = "gone", nil
		}),
	}
	requests := []v2alpha1.OperationRequest{{Action: v2alpha1.OperationActionApprove}, {Action: v2alpha1.OperationActionSkip}, {Action: v2alpha1.OperationActionSuspend},
		{Action: v2alpha1.OperationActionResume}, {Action: v2alpha1.OperationActionTerminate}, {Action: v2alpha1.OperationActionRestart},
		{Action: v2alpha1.OperationActionRestart, Cluster: "prod-eu"}, {Action: v2alpha1.OperationActionRestart, Cluster: "prod-us"},
		{Action: v2alpha1.OperationActionRestart, FailedOnly: true}, {Action: v2alpha1.OperationActionRestart, Only: true}, {Action: v2alpha1.OperationActionTerminate, Step: "a"}}

	said := map[string]int{}
	for _, mode := range []access.Mode{access.ModeEnforce, access.ModeAudit} {
		for who, may := range map[string]map[string]bool{"ann": all, "bob": all, "runner": run, "approver": approve, "one cluster": oneCluster, "nobody": nil} {
			for state, op := range ops {
				t.Run(fmt.Sprintf("%s/%s/%s", mode, who, state), func(t *testing.T) {
					access.AccessMode = mode
					decider := &grants{allow: may}
					info := authnv1.UserInfo{Username: who, Groups: []string{"payments-oncall"}}
					before := op.DeepCopy()
					answers, err := (&Validator{Client: hub, Live: hub, Decider: decider, Self: &Self{name: vela}}).Answers(context.Background(), info, op, requests)
					require.NoError(t, err)
					require.Equal(t, before, op)
					require.Len(t, decider.asked, len(asSet(decider.asked)), "each question is asked once")
					for i, request := range requests {
						plain, forced := admits(t, hub, &grants{allow: may}, info, op, request), admission.Response{}
						is, got := plain, answers[i]
						if request.Action == v2alpha1.OperationActionRestart && !plain.Allowed {
							request.Force = true
							forced = admits(t, hub, &grants{allow: may}, info, op, request)
							is = forced
						}
						require.Equal(t, is.Allowed, got.Allowed, "%+v: %v", request, is.Result)
						require.Equal(t, !plain.Allowed && forced.Allowed, got.NeedsForce, "%+v", request)
						require.Equal(t, is.Warnings, got.Warnings)
						why := is
						if got.NeedsForce {
							why = plain
						}
						if why.Allowed {
							require.Empty(t, got.Reason)
							said["allowed"]++
							continue
						}
						for _, part := range strings.Split(got.Reason, "; ") {
							require.Contains(t, why.Result.Message, part)
						}
						require.NotEmpty(t, got.Reason)
						require.NotContains(t, got.Reason, "Forbidden:")
						if why.Result.Details != nil {
							require.Equal(t, why.Result.Details.Causes, got.Causes)
						} else {
							require.Empty(t, got.Causes)
						}
						if got.NeedsForce {
							said["force"]++
						} else {
							said["refused"]++
						}
					}
				})
			}
		}
	}
	for _, kind := range []string{"allowed", "force", "refused"} {
		require.Positive(t, said[kind], "no case is %s", kind)
	}
}

func asSet(all []string) map[string]bool {
	out := map[string]bool{}
	for _, a := range all {
		out[a] = true
	}
	return out
}
