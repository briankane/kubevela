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
	"testing"

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

func vpc(change ...func(si *v1beta1.SharedInfrastructure)) *v1beta1.SharedInfrastructure {
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "vpc"},
		Spec: v1beta1.SharedInfrastructureSpec{BlueprintRef: v1beta1.BlueprintReference{Name: "network"}}}
	si.Status.DispatchedRevision = "network-v1.2.0"
	for _, c := range change {
		c(si)
	}
	return si
}

func ask(t *testing.T, op admissionv1.Operation, who string, was, next *v1beta1.SharedInfrastructure, there ...client.Object) admission.Response {
	t.Helper()
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	req := admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Operation: op, UserInfo: authnv1.UserInfo{Username: who}}}
	for si, into := range map[*v1beta1.SharedInfrastructure]*runtime.RawExtension{was: &req.OldObject, next: &req.Object} {
		if si != nil {
			raw, err := json.Marshal(si)
			require.NoError(t, err)
			into.Raw = raw
		}
	}
	return Validator{Reader: fake.NewClientBuilder().WithScheme(s).WithObjects(there...).Build()}.Handle(context.Background(), req)
}

func TestWhatOthersRequireStays(t *testing.T) {
	needs := []v1beta1.SpokeClusterRequirement{{Name: "net", Revision: "web-v1.0.0", Blueprint: "network", Version: "^1.0", Use: v1beta1.RequireOne, Met: true,
		Clusters: []v1beta1.SpokeRequiredCluster{{Name: "vpc", Kind: v1beta1.SharedInfrastructureKind}}}}
	cluster := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web-0"}, Status: v1beta1.SpokeClusterStatus{Requirements: needs}}
	pool := &v1beta1.ClusterPool{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web"}, Status: v1beta1.ClusterPoolStatus{Requirements: needs}}
	follow := func(name, revision string) func(si *v1beta1.SharedInfrastructure) {
		return func(si *v1beta1.SharedInfrastructure) {
			si.Spec.BlueprintRef = v1beta1.BlueprintReference{Name: name, Revision: revision}
		}
	}
	override := func(si *v1beta1.SharedInfrastructure) {
		si.Annotations = map[string]string{v1beta1.AnnotationBreakRequirements: "true"}
	}
	for name, next := range map[string]*v1beta1.SharedInfrastructure{"deleted": nil, "another blueprint": vpc(follow("edge", "")), "out of range": vpc(follow("network", "network-v2.0.0"))} {
		t.Run(name, func(t *testing.T) {
			op, was := admissionv1.Update, vpc()
			if next == nil {
				op = admissionv1.Delete
			}
			for by, there := range map[string]client.Object{"web-0": cluster, "pool web": pool} {
				resp := ask(t, op, "ann", was, next, was, there)
				require.False(t, resp.Allowed)
				require.Contains(t, resp.Result.Message, "SharedInfrastructure vpc breaks what requires it: "+by+" requires network ^1.0")
			}
			if next == nil {
				override(was)
			} else {
				override(next)
			}
			resp := ask(t, op, "ann", was, next, was, cluster)
			require.True(t, resp.Allowed)
			require.Len(t, resp.Warnings, 1)
		})
	}
	require.True(t, ask(t, admissionv1.Update, "ann", vpc(), vpc(follow("network", "network-v1.9.0")), vpc(), cluster).Allowed)
	require.True(t, ask(t, admissionv1.Update, "ann", vpc(), vpc(func(si *v1beta1.SharedInfrastructure) {
		si.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"vpc":{"cidr":"10.0.0.0/8"}}`)}
	}), vpc(), cluster).Allowed)
	require.True(t, ask(t, admissionv1.Delete, clusterrequires.NamespaceController, vpc(), nil, vpc(), cluster).Allowed)
	require.True(t, ask(t, admissionv1.Delete, "ann", vpc(), nil, vpc()).Allowed)
}

func TestItsNameIsNoClusters(t *testing.T) {
	resp := ask(t, admissionv1.Create, "ann", nil, vpc(), &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "vpc"}})
	require.False(t, resp.Allowed)
	require.Contains(t, resp.Result.Message, "a SpokeCluster in this namespace has the name vpc")
	require.True(t, ask(t, admissionv1.Create, "ann", nil, vpc()).Allowed)
}
