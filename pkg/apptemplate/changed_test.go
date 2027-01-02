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
package apptemplate

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	common2 "github.com/oam-dev/kubevela/pkg/utils/common"
)

// crateServer is demo/v1alpha1/server as its addon installed it, and the revision it is at.
func crateServer(version, revision, hash string) []client.Object {
	def := v1beta1.ComponentDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: oam.SystemDefinitionNamespace, Name: "demo-v1alpha1-server",
			Labels:      map[string]string{"definition.oam.dev/crate": "demo", "definition.oam.dev/crate-api-version": "v1alpha1", "definition.oam.dev/name": "server"},
			Annotations: map[string]string{"definition.oam.dev/crate-full-name": "demo-v1alpha1-server"}},
		Spec:   v1beta1.ComponentDefinitionSpec{Crate: "demo", APIVersion: "v1alpha1", Version: version},
		Status: v1beta1.ComponentDefinitionStatus{LatestRevision: &common.Revision{Name: revision, RevisionHash: hash}},
	}
	return []client.Object{&def, &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Namespace: def.Namespace, Name: revision},
		Spec: v1beta1.DefinitionRevisionSpec{DefinitionType: common.ComponentType, ComponentDefinition: def}}}
}

func unrevised() []client.Object {
	def := crateServer("", "demo-v1alpha1-server-v1", "aaa")[0].(*v1beta1.ComponentDefinition)
	def.Status.LatestRevision = nil
	return []client.Object{def}
}

func TestChanged(t *testing.T) {
	ctx := context.Background()
	hub := func(objs ...client.Object) client.Client {
		return fake.NewClientBuilder().WithScheme(common2.Scheme).WithObjects(objs...).Build()
	}
	published := func(objs []client.Object) []v1alpha1.PinnedDefinition {
		pinned, err := Resolve(oamutil.SetNamespaceInCtx(ctx, oam.SystemDefinitionNamespace), hub(objs...), v1alpha1.TemplateRequires{Definitions: []v1alpha1.RequiredDefinition{{Kind: v1alpha1.DefinitionKindComponent, Name: "demo/v1alpha1/server"}}})
		require.NoError(t, err)
		return pinned
	}
	const kind, name = v1alpha1.DefinitionKindComponent, "demo/v1alpha1/server"
	plain := published(crateServer("", "demo-v1alpha1-server-v1", "aaa"))
	require.Equal(t, "aaa", plain[0].RevisionHash)

	for what, c := range map[string]struct {
		pinned []v1alpha1.PinnedDefinition
		now    []client.Object
		want   []ChangedDefinition
	}{
		"as it was": {plain, crateServer("", "demo-v1alpha1-server-v1", "aaa"), nil},
		"upgraded":  {plain, crateServer("", "demo-v1alpha1-server-v2", "bbb"), []ChangedDefinition{{Kind: kind, Name: name}}},
		"back to what it was, as another revision":                 {plain, crateServer("", "demo-v1alpha1-server-v3", "aaa"), nil},
		"installed again with other content, as the same revision": {plain, crateServer("", "demo-v1alpha1-server-v1", "ccc"), []ChangedDefinition{{Kind: kind, Name: name}}},
		"with versions": {published(crateServer("1.0.0", "demo-v1alpha1-server-v1.0.0", "aaa")), crateServer("1.1.0", "demo-v1alpha1-server-v1.1.0", "bbb"),
			[]ChangedDefinition{{Kind: kind, Name: name, From: "1.0.0", To: "1.1.0"}}},
		"being applied again":           {plain, unrevised(), nil},
		"gone":                          {plain, nil, []ChangedDefinition{{Kind: kind, Name: name, Gone: true}}},
		"published before it was noted": {[]v1alpha1.PinnedDefinition{{Kind: kind, Name: name, Type: name}}, crateServer("", "demo-v1alpha1-server-v2", "bbb"), nil},
		"held at a revision":            {[]v1alpha1.PinnedDefinition{{Kind: kind, Name: "web", Type: "web@v1", RevisionHash: "aaa"}}, nil, nil},
	} {
		t.Run(what, func(t *testing.T) {
			got, err := Changed(ctx, hub(c.now...), c.pinned)
			require.NoError(t, err)
			require.Equal(t, c.want, got)
		})
	}
}
