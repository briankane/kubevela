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
	"encoding/json"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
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
	against := op(nil, "eu")
	against.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}
	require.True(t, eu.Has(against))
	require.False(t, web.Has(against))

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
		"every one":                  {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone, ClusterSelector: &metav1.LabelSelector{}}, []string{"bare", "eu", "us"}},
		"those it selects":           {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}}, []string{"eu"}},
		"none where it says none":    {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone}, nil},
		"every one, for a cluster's": {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster}, []string{"bare", "eu", "us"}},
		"those a cluster's selects":  {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}}, []string{"eu"}},
		"none for an Application's":  {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeApplication, ClusterSelector: &metav1.LabelSelector{}}, nil},
		"none for a hook's":          {v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeNone, ClusterSelector: &metav1.LabelSelector{}, Hook: &v2alpha1.OperationHook{}}, nil},
	} {
		got, err := FitsClusters(&tc.attach, clusters)
		require.NoError(t, err)
		require.Equal(t, tc.want, got, name)
	}
}

func TestTheTargetOfWhatIsRunForACluster(t *testing.T) {
	ctx := context.Background()
	tmpl := func(ns, name string, scope v2alpha1.OperationAttachScope) *v2alpha1.OperationTemplate {
		return &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}, Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: scope}}}
	}
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(tmpl("vela-system", "rotate", v2alpha1.OperationAttachScopeCluster), tmpl("infra", "report", v2alpha1.OperationAttachScopeNone)).Build()
	target, err := TargetIn(ctx, cli, "infra", "rotate", "eu")
	require.NoError(t, err)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}, target)
	_, err = TargetIn(ctx, cli, "infra", "rotate", "local")
	require.ErrorContains(t, err, "OperationTemplate rotate runs against a cluster, and this is run in the hub")
	for _, name := range []string{"report", "gone"} {
		target, err = TargetIn(ctx, cli, "infra", name, "local")
		require.NoError(t, err)
		require.Nil(t, target)
	}
}

func TestWhatAStepReadsOfACluster(t *testing.T) {
	ctx := context.Background()
	app := func(name, cluster string) *v1beta1.Application {
		return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name}, Status: common.AppStatus{Services: []common.ApplicationComponentStatus{{Name: "web", Cluster: cluster}}}}
	}
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(app("shop", "eu"), app("blog", "us")).Build()
	bare := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "us"}}
	full := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", Labels: map[string]string{"region": "eu"}}}
	full.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "base"}
	full.Status = v1beta1.SpokeClusterStatus{DispatchedRevision: "base-v1.2.0", ClusterInfo: &v1beta1.SpokeClusterInfo{KubernetesVersion: "v1.34.1", Platform: "EKS", Region: "eu-west-1"},
		Planes: []v1beta1.SpokeClusterPlane{{Name: "network", Outputs: map[string]string{"vpc": "vpc-1"}}, {Name: "notes"}}}
	schema := cuecontext.New().CompileString(operation.SpokeClusterContextSchema)
	for name, tc := range map[string]struct {
		sc   *v1beta1.SpokeCluster
		want string
	}{
		"all there is to say": {full, `{"name":"eu","namespace":"infra","labels":{"region":"eu"},"kubernetesVersion":"v1.34.1","platform":"EKS","region":"eu-west-1","blueprint":{"name":"base","version":"1.2.0"},
			"planes":{"network":{"outputs":{"vpc":"vpc-1"}},"notes":{"outputs":{}}},"applications":[{"name":"shop","namespace":"team"}]}`},
		"one that says nothing yet": {bare, `{"name":"us","namespace":"infra","labels":{},"kubernetesVersion":"","platform":"","region":"","blueprint":{"name":"","version":""},
			"planes":{},"applications":[{"name":"blog","namespace":"team"}]}`},
	} {
		t.Run(name, func(t *testing.T) {
			is, err := Describe(ctx, cli, tc.sc)
			require.NoError(t, err)
			got := operation.SpokeClusterContext(tc.sc.Name, tc.sc.Namespace, is)
			raw, err := json.Marshal(got)
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(raw))
			require.NoError(t, schema.Unify(schema.Context().Encode(got)).Validate(cue.Concrete(true)), "it is what a template is checked against")
		})
	}
}

func TestWhichBlueprintAClusterRuns(t *testing.T) {
	ref := func(name string) *v1beta1.BlueprintReference { return &v1beta1.BlueprintReference{Name: name} }
	for name, tc := range map[string]struct {
		spec, assigned *v1beta1.BlueprintReference
		sent           string
		want           string
	}{
		"its own":                      {spec: ref("base"), sent: "base-v1.0.0", want: "base 1.0.0"},
		"one a rollout gave it":        {assigned: ref("base"), sent: "base-v1.0.0", want: "base 1.0.0"},
		"one with a version-like name": {spec: ref("base-v2"), sent: "base-v2-v1.0.0-v3", want: "base-v2 1.0.0-v3"},
		"the last, on its way":         {spec: ref("gold"), sent: "base-v1.0.0", want: "base 1.0.0"},
		"none yet":                     {spec: ref("base"), want: " "},
	} {
		sc := &v1beta1.SpokeCluster{}
		sc.Spec.BlueprintRef, sc.Status.AssignedBlueprint, sc.Status.DispatchedRevision = tc.spec, tc.assigned, tc.sent
		is, version := RunsBlueprint(sc)
		require.Equal(t, tc.want, is+" "+version, name)
	}
}
