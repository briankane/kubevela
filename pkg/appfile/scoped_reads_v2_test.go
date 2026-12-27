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

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	oamcommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// fromLegacy converts a legacy definition to the Definitions 2.0 Definition it is,
// so it carries the template a legacy definition would.
func fromLegacy(t *testing.T, namespace, name, legacy string) *v2alpha1.Definition {
	t.Helper()
	src, err := structured.FromLegacy(legacy)
	require.NoError(t, err)
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return velacuex.WorkloadCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace}, Spec: *spec}
}

func renderV2(t *testing.T, app *v1beta1.Application, defs ...client.Object) (string, error) {
	t.Helper()
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(defs,
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "platform-creds", Namespace: "vela-system"}, Data: map[string][]byte{"token": []byte("s3cr3t")}},
		&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "settings", Namespace: "team-a"}, Data: map[string]string{"v": "mine"}},
		&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "settings", Namespace: "vela-system"}, Data: map[string]string{"v": "platform"}},
	)...).Build()
	singleton.KubeClient.Set(cli)
	t.Cleanup(func() { singleton.KubeClient.Reload() })
	prev := renderscope.DefaultGrants
	renderscope.DefaultGrants = renderscope.NewGrants(func() client.Reader { return cli }, 0)
	t.Cleanup(func() { renderscope.DefaultGrants = prev })
	af, err := NewApplicationParser(cli).GenerateAppFile(util.SetNamespaceInCtx(context.Background(), "team-a"), app)
	if err != nil {
		return "", err
	}
	comps, err := af.GenerateComponentManifests()
	if err != nil {
		return "", err
	}
	v, _ := comps[0].ComponentOutput.Object["data"].(map[string]interface{})["v"].(string)
	return v, nil
}

// A Definitions 2.0 component may not read the cluster, as a
// ComponentDefinition may not.
func TestAV2ComponentMayNotReadTheCluster(t *testing.T) {
	d := fromLegacy(t, "team-a", "v2-reader", `import "vela/kube"

"v2-reader": {type: "component", description: "Reads.", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	_s: kube.#Get & {$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "settings", namespace: "team-a"}}}
	output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name, data: v: _s.$returns.data.v}
	parameter: {}
}`)
	app := &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "team-a"},
		Spec:       v1beta1.ApplicationSpec{Components: []oamcommon.ApplicationComponent{{Name: "app", Type: "v2-reader", Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}}},
	}
	_, err := renderV2(t, app, d)
	require.ErrorContains(t, err, "kube.#Get is not available in component, trait or default-scope policy templates: Definition v2-reader (namespace team-a)")
}
