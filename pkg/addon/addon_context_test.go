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

package addon

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	velatypes "github.com/oam-dev/kubevela/apis/types"
)

// namespacedTemplate reads the namespace the addon installs into.
const namespacedTemplate = `output: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	spec: components: [{name: "ns", type: "k8s-objects", properties: objects: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "where", namespace: context.addon.namespace}}]}]
}
`

func TestTemplatesSeeTheAddonNamespace(t *testing.T) {
	pkg := &InstallPackage{Meta: Meta{Name: "kit", Version: "1.0.0"}, AppCueTemplate: ElementFile{Name: "template.cue", Data: namespacedTemplate}}
	app, _, err := RenderApp(context.Background(), pkg, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, velatypes.DefaultKubeVelaNS, app.Namespace)
	assert.Contains(t, string(app.Spec.Components[0].Properties.Raw), `"namespace":"`+velatypes.DefaultKubeVelaNS+`"`)

	pkg.Namespace = "kubevela"
	app, _, err = RenderApp(context.Background(), pkg, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "kubevela", app.Namespace)
	assert.Contains(t, string(app.Spec.Components[0].Properties.Raw), `"namespace":"kubevela"`)
}
