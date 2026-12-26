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
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestAdmitBlueprint(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	plane := func(name string, stage v1beta1.ClusterPlaneStage) *v1beta1.ClusterPlaneRevision {
		return &v1beta1.ClusterPlaneRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: name + "-v1.0.0"},
			Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Plane: v1beta1.ClusterPlaneSpec{Stage: stage}}}
	}
	blueprint := func(name, version string, planes ...string) *v1beta1.ClusterBlueprintRevision {
		out := &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: name + "-v" + version}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: version}}
		for _, p := range planes {
			out.Spec.Blueprint.Planes = append(out.Spec.Blueprint.Planes, v1beta1.ClusterBlueprintPlane{Name: p, Ref: v1beta1.BlueprintReference{Name: p, Revision: p + "-v1.0.0"}})
		}
		return out
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		plane("eks", v1beta1.ClusterPlaneProvision), plane("net", ""),
		blueprint("std", "1.0.0", "net"), blueprint("std", "2.0.0", "eks", "net"), blueprint("std", "10.0.0", "net", "eks"),
		blueprint("std-net", "20.0.0", "net"), blueprint("net", "1.0.0", "net"), blueprint("odd", "1.0.0", "gone", "eks")).Build()
	at := func(mode v1beta1.SpokeClusterMode, name, revision string) *v1beta1.SpokeCluster {
		return &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "ns", Name: "c"},
			Spec: v1beta1.SpokeClusterSpec{Mode: mode, BlueprintRef: &v1beta1.BlueprintReference{Name: name, Revision: revision}}}
	}
	const makes, joins = v1beta1.SpokeClusterModeProvision, v1beta1.SpokeClusterModeConnect
	for _, c := range []struct {
		title   string
		was, sc *v1beta1.SpokeCluster
		want    string
	}{
		{title: "makes a cluster", sc: at(makes, "std", "")},
		{title: "the newest version counts", sc: at(joins, "std", ""), want: "std-v10.0.0 has Provision planes"},
		{title: "or the one that is named", sc: at(makes, "std", "std-v1.0.0"), want: "std-v1.0.0 has no Provision plane"},
		{title: "that fits", sc: at(joins, "std", "std-v1.0.0")},
		{title: "makes nothing", sc: at(makes, "net", ""), want: "net-v1.0.0 has no Provision plane"},
		{title: "not published", sc: at(makes, "later", "")},
		{title: "a plane that is not published", sc: at(joins, "odd", "")},
		{title: "changed to one that does not fit", was: at(makes, "std", ""), sc: at(makes, "net", ""), want: "has no Provision plane"},
		{title: "left as it was", was: at(makes, "net", ""), sc: at(makes, "net", "")},
	} {
		err := AdmitBlueprint(context.Background(), cli, c.was, c.sc)
		if c.want == "" {
			require.NoError(t, err, c.title)
		} else {
			require.ErrorContains(t, err, c.want, c.title)
		}
	}
}
