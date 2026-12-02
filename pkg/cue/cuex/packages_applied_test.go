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

package cuex

import (
	"context"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

// Applying a Package reloads the compilers' external packages, so a
// definition can use it at once; applying anything else does not.
func TestPackagesAppliedReloadsTheCompilers(t *testing.T) {
	saved, savedOn := reloaders, cuex.EnableExternalPackageForDefaultCompiler
	t.Cleanup(func() { reloaders, cuex.EnableExternalPackageForDefaultCompiler = saved, savedOn })
	reloads := 0
	reloaders = []func(context.Context) error{func(context.Context) error { reloads++; return nil }}
	obj := func(apiVersion, kind string) *unstructured.Unstructured {
		u := &unstructured.Unstructured{}
		u.SetAPIVersion(apiVersion)
		u.SetKind(kind)
		return u
	}

	cuex.EnableExternalPackageForDefaultCompiler = true
	PackagesApplied(context.Background(), []*unstructured.Unstructured{obj("v1", "ConfigMap"), obj("apps/v1", "Deployment")})
	require.Equal(t, 0, reloads, "no Package applied")
	PackagesApplied(context.Background(), []*unstructured.Unstructured{obj("v1", "ConfigMap"), obj("cue.oam.dev/v1alpha1", "Package")})
	require.Equal(t, 1, reloads, "a Package applied")

	cuex.EnableExternalPackageForDefaultCompiler = false
	PackagesApplied(context.Background(), []*unstructured.Unstructured{obj("cue.oam.dev/v1alpha1", "Package")})
	require.Equal(t, 1, reloads, "the compilers read no external packages")
}
