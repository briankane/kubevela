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

package clusterblueprint

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func atLeast(v string) *v1beta1.ClusterPlaneRequirements {
	return &v1beta1.ClusterPlaneRequirements{Kubernetes: &v1beta1.KubernetesRequirement{MinVersion: v}}
}

func (e *env) runs(version string) {
	e.Helper()
	sc := e.spoke()
	sc.Status.ClusterInfo = &v1beta1.SpokeClusterInfo{KubernetesVersion: version}
	require.NoError(e, e.Status().Update(context.Background(), sc))
}

// Nothing goes on a cluster whose Kubernetes is too old, or not known, and a new version that needs more leaves it as it is.
func TestKubernetesTooOld(t *testing.T) {
	e := start(t)
	bp := e.blueprint("1.0.0", in("app", ""))
	bp.Spec.Requirements = atLeast("1.33")
	e.create(e.plane("app", "1.0.0", "", cm("web", `{"data":{"v":"1"}}`)), bp)
	e.follow("")
	e.pass()
	require.Nil(t, e.cm("web"))
	require.Equal(t, "the blueprint needs Kubernetes 1.33, and the version of the cluster isn't known yet", e.spoke().Status.Planes[0].Message)
	e.runs("v1.31.0")
	e.pass()
	require.Nil(t, e.cm("web"))
	require.Equal(t, "the blueprint needs Kubernetes 1.33, and the cluster has v1.31.0", e.spoke().Status.Planes[0].Message)
	e.runs("v1.33.0")
	e.pass()
	require.NotNil(t, e.cm("web"))

	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() { bp.Spec.Requirements = atLeast("1.34") })
	e.pass()
	e.assign("std-v2.0.0")
	e.pass()
	sc := e.spoke()
	require.Equal(t, "std-v1.0.0", sc.Status.DispatchedRevision)
	require.Equal(t, "not updated to std-v2.0.0: the blueprint needs Kubernetes 1.34, and the cluster has v1.33.0", sc.Status.Health.Message)
}

// A plane that an Application on the cluster needs is not taken away, unless whoever does it says so.
func TestAPlaneThatIsNeededStays(t *testing.T) {
	e := start(t)
	bp := e.blueprint("1.0.0", in("app", ""), in("serving", ""))
	e.create(e.plane("app", "1.0.0", "", cm("web", `{}`)), e.plane("serving", "1.0.0", "", cm("vllm", `{}`)), bp)
	e.follow("")
	e.pass()
	require.NotNil(t, e.cm("vllm"))

	ctx := context.Background()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "chat"}, Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{}}}
	e.create(app)
	app.Status.LatestRevision = &common.Revision{Name: "chat-v1", Revision: 1}
	require.NoError(t, e.Status().Update(ctx, app))
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "chat-v1"}}
	rev.Spec.Application = *app
	rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"llm-service": {Spec: v1beta1.ComponentDefinitionSpec{Requirements: &v1beta1.DefinitionRequirements{Planes: []string{"serving"}}}}}
	e.create(rev)
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "chat-" + e.ns, Labels: map[string]string{oam.LabelAppNamespace: e.ns, oam.LabelAppName: "chat", oam.LabelAppUID: "chat"}}}
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{{ClusterObjectReference: common.ClusterObjectReference{Cluster: e.spoke().Name}}}
	e.create(rt)

	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() { bp.Spec.Planes = bp.Spec.Planes[:1] })
	e.pass()
	e.assign("std-v2.0.0")
	e.pass()
	sc := e.spoke()
	require.Equal(t, "std-v1.0.0", sc.Status.DispatchedRevision)
	require.Contains(t, sc.Status.Health.Message, "not updated to std-v2.0.0: Application "+e.ns+"/chat: llm-service needs the plane serving")
	require.NotNil(t, e.cm("vllm"))

	e.change(func(sc *v1beta1.SpokeCluster) {
		sc.Annotations = map[string]string{v1beta1.AnnotationBreakRequirements: "true"}
	})
	e.pass()
	require.Equal(t, "std-v2.0.0", e.spoke().Status.DispatchedRevision)
	require.Nil(t, e.cm("vllm"))
}

// Applications that passed a cluster over for want of a plane are placed again once it has that plane, and no others are.
func TestApplicationsArePlacedOnceThePlaneIsThere(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	bp := e.blueprint("1.0.0", in("app", ""))
	e.create(e.plane("app", "1.0.0", "", cm("web", `{}`)), e.plane("serving", "1.0.0", "", cm("vllm", `{}`)), bp)
	e.create(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: e.ns, Labels: map[string]string{"region": e.ns,
		clustercommon.LabelKeyClusterCredentialType: "X509Certificate", clustercommon.LabelKeyClusterEndpointType: "Const"}},
		Data: map[string][]byte{"endpoint": []byte("https://127.0.0.1:1")}})
	e.follow("")
	e.pass()

	before := metav1.NewTime(time.Now().Add(-time.Hour).Truncate(time.Second))
	place := func(name, region, plane string) {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name}, Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{},
			Policies: []v1beta1.AppPolicy{{Name: "where", Type: v1alpha1.TopologyPolicyType, Properties: &runtime.RawExtension{Raw: []byte(`{"clusterLabelSelector":{"region":"` + region + `"}}`)}}}}}
		e.create(app)
		app.Status.LatestRevision = &common.Revision{Name: name + "-v1", Revision: 1}
		app.Status.Workflow = &common.WorkflowStatus{Finished: true, StartTime: before}
		require.NoError(t, e.Status().Update(ctx, app))
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name + "-v1"}}
		rev.Spec.Application = *app
		rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"llm-service": {Spec: v1beta1.ComponentDefinitionSpec{Requirements: &v1beta1.DefinitionRequirements{Planes: []string{plane}}}}}
		e.create(rev)
	}
	place("chat", e.ns, "serving")
	place("elsewhere", "us", "serving")
	place("other", e.ns, "app")
	place("there", e.ns, "serving")
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "there-" + e.ns, Labels: map[string]string{oam.LabelAppNamespace: e.ns, oam.LabelAppName: "there", oam.LabelAppUID: "there"}}}
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{{ClusterObjectReference: common.ClusterObjectReference{Cluster: e.spoke().Name}}}
	e.create(rt)
	again := func(name string) bool {
		app := &v1beta1.Application{}
		require.NoError(t, e.Get(ctx, client.ObjectKey{Namespace: e.ns, Name: name}, app))
		return app.Status.Workflow == nil
	}
	e.pass()
	require.False(t, again("chat"))

	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() { bp.Spec.Planes = append(bp.Spec.Planes, in("serving", "")) })
	e.pass()
	e.assign("std-v2.0.0")
	e.pass()
	require.NotNil(t, e.cm("vllm"))
	require.True(t, again("chat"))
	require.False(t, again("elsewhere"))
	require.False(t, again("other"))
	require.False(t, again("there"))
}
