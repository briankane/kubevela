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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestARevisionNeverChanges(t *testing.T) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS not set")
	}
	env := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{ErrorIfPathMissing: true, Paths: []string{
		filepath.Join("..", "..", "charts", "vela-core", "crds", "core.oam.dev_applicationtemplaterevisions.yaml")}}}
	cfg, err := env.Start()
	require.NoError(t, err)
	t.Cleanup(func() { _ = env.Stop() })
	s := runtime.NewScheme()
	require.NoError(t, v1alpha1.AddToScheme(s))
	c, err := client.New(cfg, client.Options{Scheme: s})
	require.NoError(t, err)

	rev := &v1alpha1.ApplicationTemplateRevision{ObjectMeta: metav1.ObjectMeta{Name: "redis-v1.2.0", Namespace: "default"},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: "1.2.0", Hash: "a", Template: redis(),
			Definitions: []v1alpha1.PinnedDefinition{{Kind: "component", Name: "redis-cluster", Type: "redis-cluster@v7"}}}}
	require.NoError(t, c.Create(context.Background(), rev))
	for name, patch := range map[string]string{
		"its files":       `{"spec":{"template":{"files":{"template.cue":"changed"}}}}`,
		"its definitions": `{"spec":{"definitions":[]}}`,
		"its hash":        `{"spec":{"hash":"b"}}`,
		"all of it":       `{"spec":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, c.Patch(context.Background(), rev.DeepCopy(), client.RawPatch(types.MergePatchType, []byte(patch))))
		})
	}
	require.NoError(t, c.Patch(context.Background(), rev, client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"labels":{"a":"b"}}}`))), "labels still do")
}
