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

package planeneeds

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestTakenAway(t *testing.T) {
	blueprint := func(name string, planes ...string) *v1beta1.ClusterBlueprintRevision {
		out := &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}}
		for _, p := range planes {
			out.Spec.Blueprint.Planes = append(out.Spec.Blueprint.Planes, v1beta1.ClusterBlueprintPlane{Name: p})
		}
		return out
	}
	// app has something on a cluster, and one definition that needs a plane, or none.
	app := func(name, cluster, plane string) []client.Object {
		at := metav1.ObjectMeta{Namespace: "shop", Name: name}
		a := &v1beta1.Application{ObjectMeta: at}
		a.Status.LatestRevision = &common.Revision{Name: name + "-v2"}
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: name + "-v2"}}
		d := &v1beta1.ComponentDefinition{}
		if plane != "" {
			d.Spec.Requirements = &v1beta1.DefinitionRequirements{Planes: []string{plane}}
		}
		rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"llm-service": d}
		rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{oam.LabelAppNamespace: "shop", oam.LabelAppName: name, oam.LabelAppUID: name}}}
		rt.Spec.ManagedResources = []v1beta1.ManagedResource{{ClusterObjectReference: common.ClusterObjectReference{Cluster: cluster}}}
		return []client.Object{a, rev, rt}
	}
	objs := []client.Object{blueprint("llm-v1.0.0", "net", "serving"), blueprint("llm-v2.0.0", "net")}
	for _, a := range [][]client.Object{app("chat", "eu", "serving"), app("web", "eu", ""), app("dns", "eu", "net"), app("far", "us", "serving"), app("eu-serving", "eu", "serving")} {
		objs = append(objs, a...)
	}
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(objs...).Build()
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "eu-serving"}}
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "llm", Revision: "llm-v1.0.0"}
	sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "net"}, {Name: "serving"}}
	const chat, dns = "Application shop/chat: llm-service needs the plane serving", "Application shop/dns: llm-service needs the plane net"
	for revision, want := range map[string][]string{"llm-v1.0.0": nil, "llm-v2.0.0": {chat}, "": {chat, dns}, "llm-v3.0.0": nil} {
		got, err := TakenAway(context.Background(), cli, sc, revision)
		require.NoError(t, err)
		require.Equal(t, want, got, revision)
	}

	next := sc.DeepCopy()
	next.Spec.BlueprintRef.Revision = "llm-v2.0.0"
	_, err := AdmitChange(context.Background(), cli, sc, next)
	require.EqualError(t, err, "this takes away planes that are needed: "+chat+`. Annotate it with cluster.oam.dev/break-requirements: "true" to override`)
	next.Annotations = map[string]string{v1beta1.AnnotationBreakRequirements: "true"}
	warned, err := AdmitChange(context.Background(), cli, sc, next)
	require.NoError(t, err)
	require.Equal(t, []string{"this takes away planes that are needed: " + chat}, warned)
	same, err := AdmitChange(context.Background(), cli, sc, sc)
	require.NoError(t, err)
	require.Empty(t, same)
}
