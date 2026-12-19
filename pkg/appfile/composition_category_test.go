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
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
)

func TestCompositionTypeSetsCategory(t *testing.T) {
	cd := &v1beta1.ComponentDefinition{Spec: v1beta1.ComponentDefinitionSpec{
		Schematic: &common.Schematic{CUE: &common.CUE{Template: "parameter: {}\n#apply: {errs: []}"}},
	}}
	tmpl, err := newTemplateOfCompDefinition(context.Background(), cd, nil)
	require.NoError(t, err)
	require.Equal(t, types.CUECategory, tmpl.CapabilityCategory)

	cd.Spec.Type = v1beta1.ComponentTypeComposition
	tmpl, err = newTemplateOfCompDefinition(context.Background(), cd, nil)
	require.NoError(t, err)
	require.Equal(t, types.CompositionCategory, tmpl.CapabilityCategory)
}
