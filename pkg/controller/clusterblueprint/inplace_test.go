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
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

const sized = `{"name":"$(context.cluster.name)-eks","data":{"nodes":"$(parameter.nodes)","cidr":"$(parameter.cidr)","region":"$(context.cluster.labels.region)"}}`

// sizing is a cluster that is there, made by one plane that can be given more nodes in place, with another on it.
func sizing(t *testing.T) (*env, *v1beta1.ClusterPlane, *v1beta1.ClusterBlueprint) {
	t.Helper()
	e := making(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.Credential.Kubeconfig.SecretRef.Name = "fixed" })
	eks := first(e.plane("eks", "1.0.0", `nodes: *"1" | string
cidr: *"10.0.0.0/16" | string`, cm("eks", sized)))
	eks.Spec.InPlace = &v1beta1.ClusterPlaneInPlace{Parameters: []string{"nodes"}}
	bp := e.blueprint("1.0.0", in("eks", ""), in("mon", ""))
	e.create(eks, e.plane("mon", "1.0.0", `level: *"info" | string`, cm("agent", `{"data":{"level":"$(parameter.level)"}}`)), bp)
	e.pass()
	e.connected(v1beta1.ConnectionStateConnected)
	e.pass()
	require.Equal(t, "eks=Healthy@v1.0.0 mon=Healthy@v1.0.0", e.phases())
	return e, eks, bp
}

func (e *env) properties(raw string) {
	e.Helper()
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.Properties = &runtime.RawExtension{Raw: []byte(raw)} })
	e.pass()
}

func TestWhatAClusterTakesInPlace(t *testing.T) {
	e, _, _ := sizing(t)
	require.JSONEq(t, `{"nodes":"1","cidr":"10.0.0.0/16","context.cluster.labels.region":"eu"}`, string(e.spoke().Status.Planes[0].Given.Raw))
	require.Nil(t, e.spoke().Status.Planes[1].Given)

	e.properties(`{"eks":{"nodes":"3"},"mon":{"level":"debug"}}`)
	require.Equal(t, "3", e.cm(e.ns + "-eks").Data["nodes"])
	require.Equal(t, "debug", e.cm("agent").Data["level"])
	require.Empty(t, e.spoke().Status.NeedsReplacement)

	// The planes that go on it change, and what made it stays as it is.
	e.properties(`{"eks":{"nodes":"5","cidr":"10.9.0.0/16"},"mon":{"level":"warn"}}`)
	require.Equal(t, "3", e.cm(e.ns + "-eks").Data["nodes"])
	require.Equal(t, "10.0.0.0/16", e.cm(e.ns + "-eks").Data["cidr"])
	require.Equal(t, "warn", e.cm("agent").Data["level"])
	require.Equal(t, "plane eks: cidr can't be changed on an existing cluster", e.spoke().Status.NeedsReplacement)
	require.Equal(t, v1beta1.SpokeHealthy, e.spoke().Status.Health.Status)

	// Saying what it was given all along is no change.
	e.properties(`{"eks":{"nodes":"5","cidr":"10.0.0.0/16"}}`)
	require.Equal(t, "5", e.cm(e.ns + "-eks").Data["nodes"])
	require.Empty(t, e.spoke().Status.NeedsReplacement)

	// A label that made it is no different from a parameter.
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["region"] = "us" })
	e.pass()
	require.Equal(t, "eu", e.cm(e.ns + "-eks").Data["region"])
	require.Equal(t, "plane eks: $(context.cluster.labels.region) can't be changed on an existing cluster", e.spoke().Status.NeedsReplacement)
}

// What is kept as it was made is still seen to.
func TestAPlaneThatIsKeptIsHealed(t *testing.T) {
	e, _, _ := sizing(t)
	e.properties(`{"eks":{"cidr":"10.9.0.0/16"}}`)
	require.NoError(t, admin.Delete(t.Context(), e.cm(e.ns+"-eks")))
	e.pass()
	require.Equal(t, "10.0.0.0/16", e.cm(e.ns + "-eks").Data["cidr"])
}

// Before there is a cluster nothing is lost by a change.
func TestAChangeBeforeThereIsACluster(t *testing.T) {
	e := making(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.create(first(e.plane("eks", "1.0.0", `cidr: *"10.0.0.0/16" | string`, cm("eks", `{"name":"$(context.cluster.name)-eks","data":{"cidr":"$(parameter.cidr)"}}`))),
		e.blueprint("1.0.0", in("eks", "")))
	e.pass()
	e.properties(`{"eks":{"cidr":"10.9.0.0/16"}}`)
	require.Equal(t, "10.9.0.0/16", e.cm(e.ns + "-eks").Data["cidr"])
}

func TestAVersionThatNeedsANewCluster(t *testing.T) {
	e, eks, bp := sizing(t)
	next := func(version string, change func()) {
		t.Helper()
		e.republish(eks, v1alpha1.AnnotationPlaneVersion, version, change)
		e.published()
		e.republish(bp, v1alpha1.AnnotationBlueprintVersion, version, func() { bp.Spec.Description = version })
		e.published()
		e.assign("std-v" + version)
		e.pass()
	}
	next("1.1.0", func() {
		eks.Spec.Components[0] = cm("eks", `{"name":"$(context.cluster.name)-eks","data":{"nodes":"none"}}`)
	})
	sc := e.spoke()
	require.Equal(t, "std-v1.0.0", sc.Status.DispatchedRevision)
	require.Equal(t, "plane eks: an existing cluster can't be moved from 1.0.0 to 1.1.0", sc.Status.NeedsReplacement)
	require.Contains(t, sc.Status.Health.Message, "not updated to std-v1.1.0, which needs a new cluster: plane eks")
	require.Equal(t, "1", e.cm(e.ns + "-eks").Data["nodes"])

	// A default that comes with the version is the version's to change.
	next("1.2.0", func() {
		eks.Spec.InPlace = &v1beta1.ClusterPlaneInPlace{From: "^1.0"}
		eks.Spec.Parameter = `cidr: *"10.0.0.0/8" | string
nodes: *"9" | string`
		eks.Spec.Components[0] = cm("eks", sized)
	})
	sc = e.spoke()
	require.Equal(t, "std-v1.2.0", sc.Status.DispatchedRevision)
	require.Empty(t, sc.Status.NeedsReplacement)
	require.Equal(t, "9", e.cm(e.ns + "-eks").Data["nodes"])

	// One more plane, or one less, that makes the cluster is no change that can be made.
	e.create(first(e.plane("dns", "1.0.0", "", cm("zone", `{}`))))
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.3.0", func() { bp.Spec.Planes = append(bp.Spec.Planes, in("dns", "")) })
	e.published()
	e.assign("std-v1.3.0")
	e.pass()
	require.Equal(t, "plane dns: an existing cluster can't be given another Provision plane", e.spoke().Status.NeedsReplacement)
	require.Nil(t, e.cm("zone"))

	e.assign("std-v1.2.0")
	e.pass()
	require.Empty(t, e.spoke().Status.NeedsReplacement)
	require.Equal(t, v1beta1.SpokeHealthy, e.spoke().Status.Health.Status)
}
