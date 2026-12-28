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

package v2definition

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"cuelang.org/go/cue"
	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	pkgdef "github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// A policy or a source written as a Definition runs as the X-Definition it
// converts to: its revision records that, and the runtime reads it as the
// legacy kind. A shipped one converts to the X-Definition it was written as.
func TestAV2PolicyOrSourceRunsAsItsXDefinition(t *testing.T) {
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	ctx := util.SetNamespaceInCtx(context.Background(), "default")

	for _, c := range []struct{ file, name string }{{"policy/topology.cue", "topology"}, {"source/configmap-local.cue", "configmap-local"}} {
		t.Run(c.name, func(t *testing.T) {
			legacySrc, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "..", "vela-templates", "definitions", "internal", c.file))
			require.NoError(t, err)
			want := &pkgdef.Definition{}
			require.NoError(t, want.FromCUEString(string(legacySrc), nil))

			member, err := structured.FromLegacy(string(legacySrc))
			require.NoError(t, err)
			spec, _, err := structured.Read(member, compile)
			require.NoError(t, err)
			d := &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: c.name, UID: "u1"}, Spec: *spec}
			cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(d).WithStatusSubresource(&v2alpha1.Definition{}).Build()
			r := &Reconciler{Client: cli, record: event.NewNopRecorder(), defRevLimit: 10}
			_, err = r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Namespace: "vela-system", Name: c.name}})
			require.NoError(t, err)

			for _, name := range []string{c.name, c.name + "@v1"} {
				switch want.GetKind() {
				case v1beta1.PolicyDefinitionKind:
					w, g := &v1beta1.PolicyDefinition{}, &v1beta1.PolicyDefinition{}
					require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(want.Object, w))
					require.NoError(t, util.GetCapabilityDefinition(ctx, cli, g, name, nil), name)
					sameTemplate(t, compile, w.Spec.Schematic.CUE.Template, g.Spec.Schematic.CUE.Template, "parameter")
					w.Spec.Schematic, g.Spec.Schematic = nil, nil
					require.Equal(t, w.Spec, g.Spec, name)
					require.Equal(t, w.Annotations, g.Annotations, name)
				case v1beta1.SourceDefinitionKind:
					w, g := &v1beta1.SourceDefinition{}, &v1beta1.SourceDefinition{}
					require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(want.Object, w))
					require.NoError(t, util.GetCapabilityDefinition(ctx, cli, g, name, nil), name)
					sameTemplate(t, compile, w.Spec.Schematic.CUE.Template, g.Spec.Schematic.CUE.Template, "parameter", "schema", "storage")
					w.Spec.Schematic, g.Spec.Schematic = nil, nil
					require.Equal(t, w.Spec, g.Spec, name)
					require.Equal(t, w.Annotations, g.Annotations, name)
				default:
					t.Fatalf("%s is a %s", c.file, want.GetKind())
				}
			}
		})
	}
}

// sameTemplate requires the two templates to say the same of each field:
// each subsumes the other.
func sameTemplate(t *testing.T, compile func(string) (cue.Value, error), want, got string, fields ...string) {
	t.Helper()
	// A source's template reads the binding's context.
	const context = `
context: {name: "cfg", cluster: "local", namespace: "default", appNamespace: "default", appName: "shop"}
`
	w, err := compile(want + context)
	require.NoError(t, err)
	require.NoError(t, w.Err())
	g, err := compile(got + context)
	require.NoError(t, err)
	require.NoError(t, g.Err())
	for _, f := range fields {
		wf, gf := w.LookupPath(cue.ParsePath(f)), g.LookupPath(cue.ParsePath(f))
		require.Equal(t, wf.Exists(), gf.Exists(), f)
		if !wf.Exists() {
			require.NotEqual(t, "parameter", f, "every template has a parameter")
			continue
		}
		require.NoError(t, wf.Subsume(gf), "%s: the original does not take what the converted one does", f)
		require.NoError(t, gf.Subsume(wf), "%s: the converted one does not take what the original does", f)
	}
}
