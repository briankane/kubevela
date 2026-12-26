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

package clustercredential

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func cluster(config string) *v1beta1.SpokeCluster {
	return &v1beta1.SpokeCluster{
		ObjectMeta: metav1.ObjectMeta{Name: "eu-1", Labels: map[string]string{"env": "prod"}},
		Spec: v1beta1.SpokeClusterSpec{
			Mode:         v1beta1.SpokeClusterModeProvision,
			BlueprintRef: &v1beta1.BlueprintReference{Name: "std"},
			Shared:       map[string]v1beta1.SharedInfrastructureReference{"network": {Name: "vpc"}},
			Credential: v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider,
				CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "aws", Config: &runtime.RawExtension{Raw: []byte(config)}}},
		},
		Status: v1beta1.SpokeClusterStatus{
			Planes: []v1beta1.SpokeClusterPlane{
				{Name: "cluster", Stage: v1beta1.ClusterPlaneProvision, Phase: v1beta1.SpokePlaneHealthy, Outputs: map[string]string{"role": "arn", "empty": ""}},
				{Name: "net", Stage: v1beta1.ClusterPlaneDeploy, Outputs: map[string]string{"ip": "1.2.3.4"}},
			},
			Shared: []v1beta1.SharedInfrastructureUse{{Name: "network", Outputs: map[string]string{"id": "vpc-1"}}},
		},
	}
}

func TestProblem(t *testing.T) {
	for config, want := range map[string]string{
		`{"a":"plain"}`: "",
		`{"a":"$(context.planes.cluster.role)","b":"$(context.shared.network.id)","c":"$(context.cluster.name)-$(context.cluster.labels.env)"}`: "",
		`{"a":"$(context.shared.accounts.id)"}`:    "spec.shared does not have accounts",
		`{"a":"$(properties.cluster.size)"}`:       "isn't a plain path",
		`{"a":"$(context.planes.cluster)"}`:        "it can read",
		`{"a":"$(context.planes.cluster.role.x)"}`: "it can read",
	} {
		err := Problem(cluster(config))
		if want == "" {
			require.NoError(t, err, config)
			continue
		}
		require.ErrorContains(t, err, want, config)
	}
	require.Error(t, Problem(cluster(`{"a":"$(1 + 2)"}`)))

	sc := cluster(`{"a":"$(context.planes.cluster.role)"}`)
	sc.Spec.Mode = v1beta1.SpokeClusterModeConnect
	require.ErrorContains(t, Problem(sc), "only a cluster in provision mode has planes before it is connected")
	sc = cluster(`{"a":"$(context.shared.network.id)"}`)
	sc.Spec.BlueprintRef = nil
	require.ErrorContains(t, Problem(sc), "there is no blueprintRef")
}

func TestResolve(t *testing.T) {
	sc := cluster(`{"a":"$(context.planes.cluster.role)","b":"$(context.shared.network.id)","c":"$(context.cluster.name)-$(context.cluster.labels.env)"}`)
	cred, waits, err := Resolve(sc)
	require.NoError(t, err)
	require.Empty(t, waits)
	require.JSONEq(t, `{"a":"arn","b":"vpc-1","c":"eu-1-prod"}`, string(cred.CredentialProvider.Config.Raw))
	require.Contains(t, string(sc.Spec.Credential.CredentialProvider.Config.Raw), "$(")

	for path, want := range map[string]string{
		"context.planes.cluster.empty":  "",
		"context.planes.cluster.absent": "",
		"context.planes.later.role":     "",
		"context.shared.network.absent": "",
		"context.cluster.labels.team":   "",
		"context.planes.net.ip":         "net is a Deploy plane",
	} {
		_, waits, err := Resolve(cluster(`{"a":"$(` + path + `)"}`))
		if want != "" {
			require.ErrorContains(t, err, want)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, "$("+path+") has no value yet", waits)
	}
}

func TestUnmade(t *testing.T) {
	sc := cluster(`{}`)
	require.Equal(t, "the cluster is not made yet", Unmade(sc), "nothing says that these are all of its planes")
	sc.Status.DispatchedRevision = "std-v1.0.0"
	require.Empty(t, Unmade(sc))
	sc.Status.Planes = append(sc.Status.Planes, v1beta1.SpokeClusterPlane{Name: "old", Stage: v1beta1.ClusterPlaneProvision, Phase: v1beta1.SpokePlaneRemoving})
	require.Empty(t, Unmade(sc))
	sc.Status.Planes[0].Phase = v1beta1.SpokePlaneProgressing
	require.Equal(t, "plane cluster is not healthy", Unmade(sc))
	sc.Spec.Mode = v1beta1.SpokeClusterModeConnect
	require.Empty(t, Unmade(sc))
}
