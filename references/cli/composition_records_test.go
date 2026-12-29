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
package cli

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestPrintCompositionRecords(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	raw := func(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }
	root := &v1beta1.ResourceTracker{Spec: v1beta1.ResourceTrackerSpec{Compositions: []v1beta1.CompositionEntry{
		{Path: "orders", Type: "shop-db", Settled: true, Healthy: true},
		{Path: "orders/db", Cluster: "local", Type: "dbaas-database", Settled: true, Healthy: true,
			Records:  []v1beta1.CompositionRecord{{Kind: "dbaas-database", ID: raw(`{"id":"db-1"}`)}},
			Observed: raw(`{"observedAt":"2026-12-23T11:57:00Z","drift":["size"]}`)},
		{Path: "orders/user", Type: "dbaas-user", Failed: true,
			Records: []v1beta1.CompositionRecord{{Kind: "dbaas-user", ID: raw(`{"name":"app","id":"db-1"}`)}}},
	}}}
	var b bytes.Buffer
	printCompositionRecords(&b, root, now)
	out := b.String()
	require.Contains(t, out, "Outside the cluster:")
	require.Regexp(t, `local\s+orders/db\s+dbaas-database db-1\s+drifted: size\s+3m ago`, out)
	require.Regexp(t, `local\s+orders/user\s+dbaas-user db-1/app\s+failed\s+not read yet`, out)
	require.NotContains(t, out, "shop-db")

	b.Reset()
	printCompositionRecords(&b, &v1beta1.ResourceTracker{}, now)
	require.Empty(t, b.String())
	printCompositionRecords(&b, nil, now)
	require.Empty(t, b.String())
}

func TestWithCompositionObjects(t *testing.T) {
	ref := func(kind, name string) apicommon.ClusterObjectReference {
		return apicommon.ClusterObjectReference{ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: kind, Namespace: "team-a", Name: name}}
	}
	mr := func(kind, name string) v1beta1.ManagedResource {
		return v1beta1.ManagedResource{ClusterObjectReference: ref(kind, name)}
	}
	current := &v1beta1.ResourceTracker{Spec: v1beta1.ResourceTrackerSpec{ManagedResources: []v1beta1.ManagedResource{mr("Deployment", "hello")}}}
	root := &v1beta1.ResourceTracker{Spec: v1beta1.ResourceTrackerSpec{
		ManagedResources: []v1beta1.ManagedResource{mr("Service", "front-web"), mr("ConfigMap", "kept")},
		Compositions:     []v1beta1.CompositionEntry{{Path: "front/web", Objects: []apicommon.ClusterObjectReference{ref("Service", "front-web")}}},
	}}
	got := withCompositionObjects(current, root)
	names := []string{}
	for _, m := range got.Spec.ManagedResources {
		names = append(names, m.Kind+"/"+m.Name)
	}
	require.Equal(t, []string{"Deployment/hello", "Service/front-web"}, names)
	require.Len(t, current.Spec.ManagedResources, 1)
	require.Same(t, current, withCompositionObjects(current, &v1beta1.ResourceTracker{}))
	require.Len(t, withCompositionObjects(nil, root).Spec.ManagedResources, 1)
}
