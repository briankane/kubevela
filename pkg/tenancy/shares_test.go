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
package tenancy

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
)

func thing(t *testing.T, v string) Thing {
	x, err := ParseThing(v)
	require.NoError(t, err)
	return x
}

func TestSharingAndUnsharing(t *testing.T) {
	db, key, rates := thing(t, "Config/db"), thing(t, "secret/key"), thing(t, "configmap/rates-*")
	rules := Share(nil, []string{"retail", "search/indexer"}, []Thing{db, key}, nil)
	require.Equal(t, []v1alpha1.SharingRule{{With: v1alpha1.SharingTargets{Tenants: []string{"retail"}, Projects: []string{"search/indexer"}}, Configs: []string{"db"}, Secrets: []string{"key"}}}, rules)
	require.Equal(t, rules, Share(rules, []string{"search/indexer", "retail"}, []Thing{db}, nil), "shared already, with the same two")

	more := Share(rules, []string{"retail"}, []Thing{rates}, nil)
	require.Len(t, more, 2)
	require.Len(t, rules, 1, "what was given is left as it was")

	left, err := Unshare(more, []string{"retail"}, []Thing{key})
	require.NoError(t, err)
	require.Equal(t, []v1alpha1.SharingRule{
		{With: v1alpha1.SharingTargets{Projects: []string{"search/indexer"}}, Configs: []string{"db"}, Secrets: []string{"key"}},
		{With: v1alpha1.SharingTargets{Tenants: []string{"retail"}}, Configs: []string{"db"}},
		{With: v1alpha1.SharingTargets{Tenants: []string{"retail"}}, ConfigMaps: []string{"rates-*"}}}, left, "the other keeps both, and retail the rest")
	left, err = Unshare(left, []string{"retail"}, []Thing{db, rates})
	require.NoError(t, err)
	require.Len(t, left, 1)

	for want, c := range map[string]struct{ who, what string }{
		"secret/nope is not shared with retail":                                                 {"retail", "secret/nope"},
		"configmap/rates-eu is shared with retail as part of configmap/rates-*":                 {"retail", "configmap/rates-eu"},
		"configmap/rates-* is shared with all of Tenant retail, not with retail/shop by itself": {"retail/shop", "configmap/rates-eu"},
		"secret/key is not shared with other":                                                   {"other", "secret/key"},
	} {
		_, err := Unshare(more, []string{c.who}, []Thing{thing(t, c.what)})
		require.EqualError(t, err, want)
	}

	deploy := thing(t, "Deployment.v1.apps/web")
	objects := Share(nil, []string{"retail"}, []Thing{deploy}, []string{"get", "patch"})
	require.Equal(t, []v1alpha1.SharedObjects{{Kind: "Deployment.v1.apps", Names: []string{"web"}, Verbs: []string{"get", "patch"}}}, objects[0].Objects)
	objects, err = Unshare(objects, []string{"retail"}, []Thing{deploy})
	require.NoError(t, err)
	require.Empty(t, objects)
	for _, bad := range []string{"db", "config/", "config/a/b", "deployment/web", "config/[a"} {
		_, err := ParseThing(bad)
		require.Error(t, err, bad)
	}
}

func TestWhomATenantMayShareWith(t *testing.T) {
	tenants := map[string]*v1alpha1.Tenant{}
	for name, parent := range map[string]string{"acme": "", "payments": "acme", "retail": "", "retail-eu": "retail", "search": ""} {
		tenants[name] = &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{Parent: parent}}
	}
	conns := []accessrules.Connection{{Name: "a", From: "acme", To: "retail", Configs: true}, {Name: "b", From: "search", To: "acme", Secrets: true}}
	got := SharesWith(tenants, conns, "payments")
	require.Equal(t, []Reach{{"retail", conns[0]}, {"retail-eu", conns[0]}}, got, "from one above it, and to those below the other end")
	require.True(t, Opens(got[0].Connection, ShareConfig, nil))
	require.False(t, Opens(got[0].Connection, ShareSecret, nil))
	require.Equal(t, conns[1:], SharedWithIt(tenants, conns, "payments"))
	require.Empty(t, SharesWith(tenants, conns, "retail"), "a connection goes one way")
}
