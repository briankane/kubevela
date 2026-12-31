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

package apiserver

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	openapinamer "k8s.io/apiserver/pkg/endpoints/openapi"
	"k8s.io/kube-openapi/pkg/validation/spec"

	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/openapi"
)

// kubectl finds a kind's schema by the group, version and kind written on it: with none, explain knows no such kind, and
// create refuses one for having no schema to check it by.
func TestEveryKindHasASchemaKubectlFinds(t *testing.T) {
	namer := openapinamer.NewDefinitionNamer(views.Scheme)
	found := map[string]bool{}
	for name := range openapi.GetOpenAPIDefinitions(func(string) spec.Ref { return spec.Ref{} }) {
		require.False(t, strings.Contains(name, "/"), "%s is no schema name", name)
		_, ext := namer.GetDefinitionName(name)
		gvks, _ := ext["x-kubernetes-group-version-kind"].([]interface{})
		for _, g := range gvks {
			m := g.(map[string]interface{})
			if m["group"] == views.GroupName && m["version"] == views.SchemeGroupVersion.Version {
				found[m["kind"].(string)] = true
			}
		}
	}
	for kind := range views.Scheme.KnownTypes(views.SchemeGroupVersion) {
		require.True(t, found[kind], "%s has no schema", kind)
	}
}
