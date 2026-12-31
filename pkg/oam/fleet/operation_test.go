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

package fleet

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestTheOperationsOfAPlace(t *testing.T) {
	at := func(name string) metav1.ObjectMeta { return metav1.ObjectMeta{Namespace: "infra", Name: name} }
	pool := &v1beta1.ClusterPool{ObjectMeta: at("web"), Status: v1beta1.ClusterPoolStatus{Members: []v1beta1.ClusterPoolMember{{Name: "web-b", Phase: v1beta1.PoolMemberLeaving}, {Name: "web-a"}}}}
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(pool, &v1beta1.SharedInfrastructure{ObjectMeta: at("vpc")}, &v1beta1.SpokeCluster{ObjectMeta: at("eu")}).Build()
	find := func(kind Kind, ns, name string) *Place {
		p, err := FindPlace(context.Background(), cli, kind, ns, name)
		require.NoError(t, err)
		return p
	}
	web, eu, vpc := find(KindPool, "infra", "web"), find(KindCluster, "", "eu"), find(KindShared, "infra", "vpc")
	require.Equal(t, []string{"web-a", "web-b"}, web.Clusters)
	require.Equal(t, []string{"web-b"}, web.Leaving)
	require.Equal(t, "infra", eu.Namespace)
	require.Equal(t, eu, find(KindCluster, "infra", "eu"))

	op := func(labels map[string]string, clusters ...string) *v2alpha1.Operation {
		return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Labels: labels}, Spec: v2alpha1.OperationSpec{Clusters: clusters}}
	}
	require.True(t, web.Has(op(nil, "web-a")))
	require.True(t, web.Has(op(web.OperationLabels(), "web-gone")), "one on clusters it had before")
	require.False(t, web.Has(op(nil, "eu")))
	require.True(t, eu.Has(op(eu.OperationLabels(), "eu", "web-a")))
	require.True(t, vpc.Has(op(vpc.OperationLabels(), "local")))
	require.False(t, vpc.Has(op(nil, "local")))
	onApp := op(nil, "eu")
	onApp.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}
	require.False(t, eu.Has(onApp))

	for _, kind := range []Kind{KindCluster, KindPool, KindShared} {
		_, err := FindPlace(context.Background(), cli, kind, "infra", "nope")
		require.True(t, missing(err, kind), err)
	}
}

func TestWhichClustersATemplateFits(t *testing.T) {
	clusters := map[string]labels.Set{"eu": {"region": "eu"}, "us": {"region": "us"}, "bare": nil}
	for name, tc := range map[string]struct {
		attach v2alpha1.OperationAttach
		want   []string
	}{
		"every one":                 {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone, ClusterSelector: &metav1.LabelSelector{}}, []string{"bare", "eu", "us"}},
		"those it selects":          {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}}, []string{"eu"}},
		"none where it says none":   {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone}, nil},
		"none for an Application's": {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, ClusterSelector: &metav1.LabelSelector{}}, nil},
		"none for a hook's":         {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone, ClusterSelector: &metav1.LabelSelector{}, Hook: &v2alpha1.OperationHook{}}, nil},
	} {
		got, err := FitsClusters(&tc.attach, clusters)
		require.NoError(t, err)
		require.Equal(t, tc.want, got, name)
	}
}
