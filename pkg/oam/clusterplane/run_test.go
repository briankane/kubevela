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

package clusterplane

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func world(t *testing.T) client.Client {
	s := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(s))
	run := func(name, rev string) *v1beta1.SpokeClusterPlaneRun {
		r := &v1beta1.SpokeClusterPlaneRun{Name: name, Version: "p1", Generation: 3}
		if rev != "" {
			r.Status.LatestRevision = &common.Revision{Name: rev}
		}
		return r
	}
	rev := func(name, typ, version string) *v1beta1.ApplicationRevision {
		r := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name, Annotations: map[string]string{oam.AnnotationPublishVersion: version}}}
		r.Spec.Application.Spec.Components = []common.ApplicationComponent{{Name: "web", Type: typ}}
		return r
	}
	return fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "u1"}, Status: v1beta1.SpokeClusterStatus{Planes: []v1beta1.SpokeClusterPlane{
			{Name: "net", Run: run("eu-net", "eu-net-v1")}, {Name: "begun", Run: run("eu-begun", "")}, {Name: "behind", Run: run("eu-behind", "eu-behind-v1")}, {Name: "waits"}}}},
		&v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "vpc", UID: "u2"}, Status: v1beta1.SharedInfrastructureStatus{Planes: []v1beta1.SpokeClusterPlane{{Name: "net", Run: run("vpc-net", "vpc-net-v1")}}}},
		rev("eu-net-v1", "chart@v1", "p1"), rev("eu-behind-v1", "chart@v0", "p0"), rev("vpc-net-v1", "vpc", "p1")).Build()
}

func TestDeployed(t *testing.T) {
	cli := world(t)
	apps, err := Deployed(context.Background(), cli, "")
	require.NoError(t, err)
	is := map[string]string{}
	for _, a := range apps {
		is[a.Namespace+"/"+a.Name] = a.Spec.Components[0].Type
	}
	require.Equal(t, map[string]string{"infra/eu-net": "chart@v1", "infra/vpc-net": "vpc"}, is)
	apps, err = Deployed(context.Background(), cli, "other")
	require.NoError(t, err)
	require.Empty(t, apps)
}

func TestHasRun(t *testing.T) {
	cli := world(t)
	for key, want := range map[client.ObjectKey]bool{{Namespace: "infra", Name: "eu-net"}: true, {Namespace: "infra", Name: "vpc-net"}: true, {Namespace: "infra", Name: "eu-waits"}: false, {Namespace: "x", Name: "eu-net"}: false} {
		has, err := HasRun(context.Background(), cli, key)
		require.NoError(t, err)
		require.Equal(t, want, has, key)
	}
}

// Only what is the run's is answered for it: another Application of its namespace is the hub's.
func TestRunAnswersForItsOwn(t *testing.T) {
	cli, ctx := world(t), context.Background()
	sc := &v1beta1.SpokeCluster{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "infra", Name: "eu"}, sc))
	run := NewRun(cli, nil, sc, "net")
	app := &v1beta1.Application{}
	require.NoError(t, run.Get(ctx, client.ObjectKey{Namespace: "infra", Name: "eu-net"}, app))
	require.EqualValues(t, "u1", app.UID)
	require.EqualValues(t, 3, app.Generation)
	require.Error(t, run.Delete(ctx, app))
	require.Error(t, cli.Get(ctx, client.ObjectKeyFromObject(app), &v1beta1.Application{}))
	theirs := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "theirs"}}
	require.NoError(t, run.Create(ctx, theirs))
	theirs.Labels = map[string]string{"a": "b"}
	require.NoError(t, run.Update(ctx, theirs))
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(theirs), app))
	require.Equal(t, "b", app.Labels["a"])
	require.NoError(t, run.Delete(ctx, theirs))
}
