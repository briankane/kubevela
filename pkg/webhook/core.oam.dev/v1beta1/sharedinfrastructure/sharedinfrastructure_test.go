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

package sharedinfrastructure

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	authzv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/clusterplane"
)

func vpc(change ...func(si *v1beta1.SharedInfrastructure)) *v1beta1.SharedInfrastructure {
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "vpc"}}
	si.Spec.Plane.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "id"}, {Name: "cidr"}}
	for _, c := range change {
		c(si)
	}
	return si
}

func ask(t *testing.T, op admissionv1.Operation, who string, was, next *v1beta1.SharedInfrastructure, there ...client.Object) admission.Response {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	require.NoError(t, authzv1.AddToScheme(s))
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: op, Namespace: "infra", UserInfo: authnv1.UserInfo{Username: who}}}
	for si, into := range map[*v1beta1.SharedInfrastructure]*runtime.RawExtension{was: &req.OldObject, next: &req.Object} {
		if si != nil {
			raw, err := json.Marshal(si)
			require.NoError(t, err)
			into.Raw = raw
		}
	}
	cli := interceptor.NewClient(fake.NewClientBuilder().WithScheme(s).WithObjects(there...).Build(), interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, o client.Object, _ ...client.CreateOption) error {
			if r, ok := o.(*authzv1.SubjectAccessReview); ok {
				r.Status.Allowed = r.Spec.User == "ann"
			}
			return nil
		}})
	return Validator{Reader: cli, Plane: clusterplane.New(cli)}.Handle(context.Background(), req)
}

var network = map[string]v1beta1.SharedInfrastructureReference{"network": {Name: "vpc"}}

func TestWhatIsUsedStays(t *testing.T) {
	web := &v1beta1.ClusterPool{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web"}}
	web.Spec.Template.Spec.Shared = network
	web.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cluster":{"vpc":"$(context.shared.network.id)"}}`)}
	cluster := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "legacy"}, Spec: v1beta1.SpokeClusterSpec{Shared: network}}
	cluster.Status.DispatchedRevision = "std-v1.0.0"
	rev := &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "std-v1.0.0"}}
	rev.Spec.Blueprint.Planes = []v1beta1.ClusterBlueprintPlane{{Name: "app", Properties: &runtime.RawExtension{Raw: []byte(`{"vpc":"$(context.shared.network.id)"}`)}}}
	peer := vpc(func(si *v1beta1.SharedInfrastructure) {
		si.Name, si.Spec.Shared = "gateway", network
		si.Spec.Plane.Components = []common.ApplicationComponent{{Name: "c", Type: "t", Properties: web.Spec.Template.Spec.Properties}}
	})
	without := func(output string) *v1beta1.SharedInfrastructure {
		return vpc(func(si *v1beta1.SharedInfrastructure) {
			si.Spec.Plane.Outputs = slices.DeleteFunc(si.Spec.Plane.Outputs, func(o v1beta1.ClusterPlaneOutput) bool { return o.Name == output })
		})
	}
	override := func(si *v1beta1.SharedInfrastructure) *v1beta1.SharedInfrastructure {
		si.Annotations = map[string]string{v1beta1.AnnotationBreakRequirements: "true"}
		return si
	}
	for by, there := range map[string][]client.Object{"pool web": {web}, "legacy": {cluster, rev}, "gateway": {peer}} {
		t.Run(by, func(t *testing.T) {
			resp := ask(t, admissionv1.Delete, "ann", vpc(), nil, there...)
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, "deleting SharedInfrastructure vpc breaks what uses it: "+by)
			resp = ask(t, admissionv1.Update, "ann", vpc(), without("id"), there...)
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, by+" reads id")
			require.True(t, ask(t, admissionv1.Update, "ann", vpc(), without("cidr"), there...).Allowed, "nobody reads it")
			resp = ask(t, admissionv1.Update, "ann", vpc(), override(without("id")), there...)
			require.True(t, resp.Allowed)
			require.Len(t, resp.Warnings, 1)
			require.True(t, ask(t, admissionv1.Delete, "ann", override(vpc()), nil, there...).Allowed)
			require.True(t, ask(t, admissionv1.Delete, clusterrequires.NamespaceController, vpc(), nil, there...).Allowed)
		})
	}
	require.True(t, ask(t, admissionv1.Delete, "ann", vpc(), nil).Allowed)
}

func TestItCannotUseItself(t *testing.T) {
	uses := func(name, of string) *v1beta1.SharedInfrastructure {
		return vpc(func(si *v1beta1.SharedInfrastructure) {
			si.Name, si.Spec.Shared = name, map[string]v1beta1.SharedInfrastructureReference{"x": {Name: of}}
		})
	}
	for _, there := range [][]client.Object{{uses("b", "a")}, {uses("b", "c"), uses("c", "a")}} {
		resp := ask(t, admissionv1.Create, "ann", nil, uses("a", "b"), there...)
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "it would use itself: a > b > ")
	}
	require.False(t, ask(t, admissionv1.Create, "ann", nil, uses("a", "a")).Allowed)
	require.True(t, ask(t, admissionv1.Create, "ann", nil, uses("a", "b"), uses("b", "c")).Allowed)
}

func TestWhoMayGiveItATrigger(t *testing.T) {
	nightly := vpc(func(si *v1beta1.SharedInfrastructure) {
		si.Spec.Plane.Triggers = []v1beta1.ClusterPlaneTrigger{{Name: "nightly", Operation: v1beta1.ClusterPlaneTriggerOperation{Template: "backup", ServiceAccountName: "ops"}}}
	})
	backup := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "backup"},
		Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone}}}
	require.True(t, ask(t, admissionv1.Create, "ann", nil, nightly, backup).Allowed)
	for op, was := range map[admissionv1.Operation]*v1beta1.SharedInfrastructure{admissionv1.Create: nil, admissionv1.Update: vpc()} {
		resp := ask(t, op, "bob", was, nightly, backup)
		require.False(t, resp.Allowed)
		require.Contains(t, resp.Result.Message, "spec.plane.triggers[0].operation.serviceAccountName")
	}
	changed := nightly.DeepCopy()
	changed.Spec.DeletionPolicy = v1beta1.SharedDeletionPolicyOrphan
	require.True(t, ask(t, admissionv1.Update, "bob", nightly, changed, backup).Allowed, "the triggers are as they were")
}

func TestAStepAlwaysSkippedIsRefused(t *testing.T) {
	tells := func(cond string, change ...func(si *v1beta1.SharedInfrastructure)) *v1beta1.SharedInfrastructure {
		return vpc(append(change, func(si *v1beta1.SharedInfrastructure) {
			si.Spec.Plane.Workflow = &v1beta1.Workflow{Steps: []wfv1alpha1.WorkflowStep{
				{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "make", Type: "apply-component"}},
				{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "tell", Type: "notification", If: cond}}}}
		})...)
	}
	require.True(t, ask(t, admissionv1.Create, "ann", nil, tells(`status.make.failed && "$(context.infrastructure.name)" == "vpc"`)).Allowed)
	resp := ask(t, admissionv1.Create, "ann", nil, tells("failure()"))
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "spec.plane.workflow.steps[1].if: Invalid value")
	require.Contains(t, resp.Result.Message, "write status.make.failed")
	require.False(t, ask(t, admissionv1.Update, "ann", tells("always"), tells("failure()")).Allowed)
	require.True(t, ask(t, admissionv1.Update, "ann", tells("failure()"), tells("failure()", func(si *v1beta1.SharedInfrastructure) {
		si.Spec.DeletionPolicy = "retain"
	})).Allowed, "one stored before the check can have something else changed")
	require.True(t, ask(t, admissionv1.Delete, "ann", tells("failure()"), nil).Allowed)
}
