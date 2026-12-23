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

package apptrigger

import (
	"context"
	"testing"

	"cuelang.org/go/cue"

	"github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"
)

func cuexPackage(namespace, name, path string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "cue.oam.dev/v1alpha1",
		"kind":       "Package",
		"metadata":   map[string]interface{}{"name": name, "namespace": namespace},
		"spec": map[string]interface{}{
			"path":     path,
			"provider": map[string]interface{}{"endpoint": "https://provider.example", "protocol": "http"},
			"templates": map[string]interface{}{"ext/cue": `package ext
#Notify: {
	#do:       "notify"
	#provider: "` + name + `"
	$params: message: string
	$returns: id?: string
}`},
		},
	}}
}

func TestAnActionImportsThePlatformsPackagesOnly(t *testing.T) {
	orig := cuex.EnableExternalPackageForDefaultCompiler
	cuex.EnableExternalPackageForDefaultCompiler = true
	t.Cleanup(func() { cuex.EnableExternalPackageForDefaultCompiler = orig })

	dyn := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{v1alpha1.PackageGroupVersionResource: "PackageList"},
		cuexPackage("vela-system", "notifier", "ext/notifier"),
		cuexPackage("team-a", "theirs", "ext/theirs"))
	compiler := newActionCompiler(dyn)
	// resolves reports whether path's #Notify is the Package's, read back
	// from the compiled value.
	resolves := func(path string) bool {
		v, err := compiler.CompileStringWithOptions(context.Background(), `
import n "`+path+`"
do: n.#Notify.#do
`, cuex.DisableResolveProviderFunctions{})
		if err != nil {
			return false
		}
		do, err := v.LookupPath(cue.ParsePath("do")).String()
		return err == nil && do == "notify"
	}
	require.True(t, resolves("ext/notifier"), "a Package in vela-system")
	require.False(t, resolves("ext/theirs"), "a tenant's Package is not loaded")
	require.False(t, resolves("ext/nowhere"))
}
