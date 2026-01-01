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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestOnlyWhatAPoolRunsSaysThatAPoolWaitsForIt(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(s))
	require.NoError(t, v1beta1.AddToScheme(s))
	require.NoError(t, v2alpha1.AddToScheme(s))
	const ns, ops = "payments-prod", "system:serviceaccount:payments-prod:ops"
	smoke := template(ns, "smoke", "Safe")
	require.NoError(t, unstructured.SetNestedField(smoke.Object, "None", "spec", "attach", "scope"))
	pool := &v1beta1.ClusterPool{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "web", UID: "web"}}
	pool.Spec.Operations = []v1beta1.ClusterPoolOperation{{When: v1beta1.PoolJoin, Template: "smoke", ServiceAccountName: "ops"}}
	of := func(name, uid string) *v1beta1.SpokeCluster {
		return &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, OwnerReferences: []metav1.OwnerReference{
			{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: "ClusterPool", Name: "web", UID: "web", Controller: ptr.To(uid == "web")}}}}
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(smoke, pool, of("web-0", "web"), of("alone", ""), cluster("web-0", "eu"), cluster("alone", "eu")).Build()
	for name, tc := range map[string]struct {
		who, pool, cluster, when string
		more                     map[string]interface{}
		refused                  string
	}{
		"as the pool has it":       {who: ops, pool: "web", cluster: "web-0", when: "join"},
		"by somebody else":         {who: "alice", pool: "web", cluster: "web-0", when: "join", refused: "pool web has no such Operation at join"},
		"at another point":         {who: ops, pool: "web", cluster: "web-0", when: "beforeRemove", refused: "no such Operation at beforeRemove"},
		"for a cluster of no pool": {who: ops, pool: "web", cluster: "alone", when: "join", refused: "pool web has no cluster alone"},
		"for no pool":              {who: ops, pool: "gone", cluster: "web-0", when: "join", refused: "pool gone has no cluster web-0"},
		"somewhere else as well":   {who: ops, pool: "web", cluster: "web-0", when: "join", more: map[string]interface{}{"clusters": []interface{}{"web-0", "alone"}}, refused: "on no other"},
		"with a migration": {who: ops, pool: "web", cluster: "web-0", when: "join", more: map[string]interface{}{"migration": map[string]interface{}{"from": "a", "to": "b", "revision": "c"}},
			refused: "is not for a pool"},
	} {
		t.Run(name, func(t *testing.T) {
			spec := map[string]interface{}{"template": "smoke", "clusters": []interface{}{tc.cluster}, "pool": map[string]interface{}{"name": tc.pool, "cluster": tc.cluster, "when": tc.when}}
			for k, v := range tc.more {
				spec[k] = v
			}
			req := request(spec)
			req.UserInfo.Username = tc.who
			raw := &unstructured.Unstructured{}
			require.NoError(t, raw.UnmarshalJSON(req.Object.Raw))
			require.NoError(t, unstructured.SetNestedField(raw.Object, tc.who, "spec", "invoker", "user"))
			var err error
			req.Object.Raw, err = raw.MarshalJSON()
			require.NoError(t, err)
			resp := (&Validator{Client: c, Live: c, Decider: everything{}}).Handle(context.Background(), req)
			require.Equal(t, tc.refused == "", resp.Allowed, "%+v", resp.Result)
			if tc.refused != "" {
				require.Contains(t, resp.Result.Message, tc.refused)
			}
		})
	}
}
