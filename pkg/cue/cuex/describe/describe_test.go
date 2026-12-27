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

package describe

import (
	"testing"

	cuexv1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Every package built into KubeVela reads, so none is listed without its functions.
func TestBuiltinsParse(t *testing.T) {
	for _, b := range Builtins() {
		d := b.Detail()
		assert.Empty(t, d.Issue, b.Package.GetPath())
		assert.NotNil(t, d.Types, "a package without types still lists them, empty")
	}
}

// vela/kube is two packages: the one components import and the one workflow
// steps do. vela/helm is the same for both, so it is one.
func TestBuiltinsMergeByTemplates(t *testing.T) {
	var kube, helm []*Summary
	for _, b := range Builtins() {
		switch b.Package.GetPath() {
		case "vela/kube":
			kube = append(kube, b.Summary())
		case "vela/helm":
			helm = append(helm, b.Summary())
		}
	}
	require.Len(t, kube, 2)
	assert.Equal(t, []string{"components"}, kube[0].UsedBy)
	assert.Equal(t, []string{"workflow steps"}, kube[1].UsedBy)
	assert.Equal(t, "workflow-steps", kube[1].Variant)
	require.Len(t, helm, 1)
	assert.Equal(t, []string{"components", "workflow steps"}, helm[0].UsedBy)
}

func TestDescribePackage(t *testing.T) {
	pkg := &cuexv1alpha1.Package{
		ObjectMeta: metav1.ObjectMeta{Name: "mysql", Namespace: "vela-system"},
		Spec: cuexv1alpha1.PackageSpec{
			Path: "ext/db/mysql",
			Provider: &cuexv1alpha1.Provider{
				Protocol: cuexv1alpha1.ProtocolHTTP,
				Endpoint: "https://render/mysql",
				Header:   map[string]string{"Authorization": "Bearer secret"},
			},
			Templates: map[string]string{"mysql.cue": mysqlTemplate},
		},
	}
	d := Describe(pkg)
	assert.Equal(t, "mysql", d.PackageName)
	assert.Equal(t, 1, d.Summary.Functions)
	assert.Equal(t, 1, d.Files)
	assert.Equal(t, []string{"Authorization"}, d.Provider.Headers, "header names, never their values")
	require.Len(t, d.FileList, 1)

	pkg.Spec.Templates = map[string]string{"bad.cue": "package ext\n#Broken: {"}
	d = Describe(pkg)
	assert.NotEmpty(t, d.Issue)
	assert.Equal(t, 0, d.Summary.Functions)
	require.Len(t, d.FileList, 1, "a file that does not parse is still listed")
}
