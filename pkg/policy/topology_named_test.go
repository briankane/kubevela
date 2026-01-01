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

package policy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestTopologyNamesEnvironmentsAndTargets(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	cluster := func(name, region string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "region": region}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(cluster("eu", "eu"), cluster("us", "us"),
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"}, Status: v1alpha1.ProjectStatus{
			Namespace: "shop-web", Phase: v1alpha1.NamespaceReady,
			Environments: []v1alpha1.EnvironmentStatus{{Name: "default", Namespace: "shop-web", Phase: v1alpha1.NamespaceReady, Destinations: []string{"local/shop-web"}},
				{Name: "prod", Namespace: "shop-web-prod", Phase: v1alpha1.NamespaceReady, Destinations: []string{"eu/shop-web-prod", "us/shop-web-prod"}},
				{Name: "old", Namespace: "shop-web-old", Phase: v1alpha1.NamespaceConflict, Message: "namespace shop-web-old is someone's"}},
			Targets: []v1alpha1.TargetStatus{{Name: "prod-eu", Environment: "prod", Destinations: []string{"eu/shop-web-prod"}},
				{Name: "home", Destinations: []string{"local/shop-web"}}, {Name: "broken", Message: "no environment qa"}}}}).Build()
	at := func(pairs ...string) []v1alpha1.PlacementDecision {
		var out []v1alpha1.PlacementDecision
		for i := 0; i < len(pairs); i += 2 {
			out = append(out, v1alpha1.PlacementDecision{Cluster: pairs[i], Namespace: pairs[i+1]})
		}
		return out
	}
	for name, tc := range map[string]struct {
		ns, props string
		want      []v1alpha1.PlacementDecision
		err       string
		old       bool
	}{
		"an environment":            {props: `{"environment":"prod"}`, want: at("eu", "shop-web-prod", "us", "shop-web-prod")},
		"default":                   {props: `{"environment":"default"}`, want: at("local", "shop-web")},
		"on some of its clusters":   {props: `{"environment":"prod","clusters":["us"]}`, want: at("us", "shop-web-prod")},
		"by label":                  {props: `{"environment":"prod","clusterLabelSelector":{"region":"eu"}}`, want: at("eu", "shop-web-prod")},
		"targets, each place once":  {props: `{"targets":["prod-eu","home","prod-eu"]}`, want: at("eu", "shop-web-prod", "local", "shop-web")},
		"a cluster it lacks":        {props: `{"environment":"default","clusters":["us"]}`, err: "environment default is not on cluster us"},
		"no cluster has the labels": {props: `{"environment":"prod","clusterLabelSelector":{"region":"mars"}}`, err: "failed to find any cluster"},
		"that being fine":           {props: `{"environment":"prod","clusterLabelSelector":{"region":"mars"},"allowEmpty":true}`, want: at()},
		"an unknown environment":    {props: `{"environment":"qa"}`, err: "project shop/web has no environment qa (it has default, old, prod)"},
		"one it does not hold":      {props: `{"environment":"old"}`, err: "namespace shop-web-old is someone's"},
		"an unknown target":         {props: `{"targets":["prod-us"]}`, err: "project shop/web has no target prod-us (it has broken, home, prod-eu)"},
		"a target that is no use":   {props: `{"targets":["broken"]}`, err: "target broken: no environment qa"},
		"outside a project":         {ns: "plain", props: `{"environment":"prod"}`, err: "namespace plain is no project's"},
		"environment and namespace": {props: `{"environment":"prod","namespace":"x"}`, err: "environment or namespace, not both"},
		"the old selector, unread":  {props: `{"environment":"prod","clusterSelector":{"region":"eu"}}`, err: "clusterSelector is not read"},
		"beside the one read":       {props: `{"environment":"prod","clusterSelector":{"region":"us"},"clusterLabelSelector":{"region":"eu"}}`, err: "clusterSelector is not read"},
		"beside targets":            {props: `{"targets":["home"],"clusterSelector":{"region":"eu"}}`, err: "clusterSelector is not read"},
		"the old selector, read":    {props: `{"environment":"prod","clusterSelector":{"region":"eu"}}`, old: true, want: at("eu", "shop-web-prod")},
		"alone, unread":             {props: `{"clusterSelector":{"region":"eu"}}`, want: at("local", "")},
		"alone, read":               {props: `{"clusterSelector":{"region":"eu"}}`, old: true, want: at("eu", "")},
		"targets and clusters":      {props: `{"targets":["home"],"clusters":["eu"]}`, err: "targets on their own"},
	} {
		t.Run(name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.DeprecatedPolicySpec, tc.old)
			ns := tc.ns
			if ns == "" {
				ns = "shop-web"
			}
			got, err := GetPlacementsFromTopologyPolicies(context.Background(), cli, ns, []v1beta1.AppPolicy{{Name: "t", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(tc.props)}}}, true)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.ElementsMatch(t, tc.want, got)
		})
	}
}
