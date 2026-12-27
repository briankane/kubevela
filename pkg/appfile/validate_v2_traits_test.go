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

package appfile

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
)

// A trait stored as a v2 Definition has no TraitDefinition: admission reads
// its stage from its header, and evaluates it unless it is PostDispatch.
func TestValidatedTraitsOfV2Definitions(t *testing.T) {
	v2 := func(name, header string) *Trait {
		return &Trait{Name: name, CapabilityCategory: types.CUECategory, FullTemplate: &Template{
			Definition: &v2alpha1.Definition{Spec: v2alpha1.DefinitionSpec{Role: "#Trait", Header: &runtime.RawExtension{Raw: []byte(header)}}},
		}}
	}
	wl := &Component{Traits: []*Trait{
		v2("scaler", `{"attributes":{"appliesToWorkloads":["deployments.apps"]}}`),
		v2("late", `{"attributes":{"stage":"PostDispatch"}}`),
	}}
	var names []string
	for _, tr := range validatedTraits(wl) {
		names = append(names, tr.Name)
	}
	require.Equal(t, []string{"scaler"}, names)
	require.False(t, wl.Traits[0].ManagesWorkload(), "a v2 trait never applies the workload itself")
	require.False(t, wl.Traits[0].ControlPlaneOnly(), "nor keeps its resources on the hub")
}
