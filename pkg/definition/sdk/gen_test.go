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

package sdk_test

import (
	"os"
	"testing"

	"github.com/kubevela/workflow/pkg/providers/builtin"
	"github.com/kubevela/workflow/pkg/providers/kube"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// The SDKs are what the schema generates; UPDATE=1 regenerates them.
func TestGeneratedSDKs(t *testing.T) {
	goSrc, err := structured.GenerateGo("sdk")
	require.NoError(t, err)
	tsSrc, err := structured.GenerateTS()
	require.NoError(t, err)
	kubeSrc, err := structured.GenerateTSKube(appsv1.Deployment{}, corev1.Service{})
	require.NoError(t, err)
	providerSrc, err := structured.GenerateTSProviders(map[string]string{
		"vela/kube":    kube.GetTemplate(),
		"vela/builtin": builtin.GetTemplate(),
	})
	require.NoError(t, err)
	goKube, err := structured.GenerateGoKube("sdk", appsv1.Deployment{}, corev1.Service{})
	require.NoError(t, err)
	goProviders, err := structured.GenerateGoProviders("sdk", map[string]string{
		"vela/kube":    kube.GetTemplate(),
		"vela/builtin": builtin.GetTemplate(),
	})
	require.NoError(t, err)
	pySchema, err := structured.GeneratePython()
	require.NoError(t, err)
	pyKube, err := structured.GeneratePyKube(appsv1.Deployment{}, corev1.Service{})
	require.NoError(t, err)
	pyProviders, err := structured.GeneratePyProviders(map[string]string{
		"vela/kube":    kube.GetTemplate(),
		"vela/builtin": builtin.GetTemplate(),
	})
	require.NoError(t, err)
	for file, want := range map[string]string{
		"python/vela_definitions/schema.py": pySchema, "python/vela_definitions/k8s.py": pyKube,
		"python/vela_definitions/providers.py": pyProviders,
		"types_gen.go":                         goSrc, "kube_gen.go": goKube, "providers_gen.go": goProviders,
		"ts/types.ts": tsSrc, "ts/k8s.ts": kubeSrc, "ts/providers.ts": providerSrc,
	} {
		if os.Getenv("UPDATE") != "" {
			require.NoError(t, os.WriteFile(file, []byte(want), 0o600))
			continue
		}
		got, err := os.ReadFile(file)
		require.NoError(t, err, "run with UPDATE=1")
		require.Equal(t, want, string(got), "%s is stale: run with UPDATE=1", file)
	}
}
