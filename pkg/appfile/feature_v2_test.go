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
	"fmt"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	velacommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func v2Def(name, header string) *v2alpha1.Definition {
	return &v2alpha1.Definition{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system"},
		Spec:       v2alpha1.DefinitionSpec{Header: &runtime.RawExtension{Raw: []byte(header)}},
	}
}

// A v2 component or trait needs the planes its header requires, as a legacy
// one needs its spec's.
func TestPlaneNeedsOfV2Definitions(t *testing.T) {
	comp := &Component{
		Type:         "llm",
		FullTemplate: &Template{Definition: v2Def("llm", `{"type":"component","attributes":{"requirements":{"planes":["serving"]}}}`)},
		Traits: []*Trait{{Name: "gpu", FullTemplate: &Template{
			Definition: v2Def("gpu", `{"type":"trait","attributes":{"requirements":{"planes":["gpus"]}}}`)}}},
	}
	require.ElementsMatch(t, []planeneeds.Need{{Definition: "llm", Plane: "serving"}, {Definition: "gpu", Plane: "gpus"}}, comp.PlaneNeeds())
}

// A v2 step is recorded with what its header says of running it again,
// which an Operation reads from the revision.
func TestV2StepIsRecordedWithItsIdempotence(t *testing.T) {
	compile := func(s string) (cue.Value, error) {
		return velacuex.WorkloadCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	for says, want := range map[string]*bool{"idempotent: true": ptr(true), "idempotent: false": ptr(false), "": nil} {
		parsed, ok, err := structured.Read(`import "vela/definition"

notify: definition.#WorkflowStep & {
	description: "x"
	`+says+`
	params: {}
}
`, compile)
		require.NoError(t, err, says)
		require.True(t, ok)
		d := &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: "notify", Namespace: "vela-system"}, Spec: *parsed}
		recorded, err := V2StepDefinition(d)
		require.NoError(t, err, says)
		require.Equal(t, want, recorded.Spec.Idempotent, says)
	}
}

func ptr[T any](v T) *T { return &v }

// A v2 component declaring itself a composition is rendered as one, through
// the composition engine; any other is rendered as CUE.
func TestV2CompositionIsLoadedAsOne(t *testing.T) {
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		v2Def("thing", `{"type":"component","attributes":{"type":"composition","workload":{"type":"autodetects.core.oam.dev"}}}`),
		v2Def("web", `{"type":"component","attributes":{"workload":{"type":"deployments.apps"}}}`),
	).Build()
	for name, want := range map[string]types.CapabilityCategory{"thing": types.CompositionCategory, "web": types.CUECategory} {
		tmpl, err := loadDefinition(context.Background(), cli, name, "component", nil)
		require.NoError(t, err)
		require.Equal(t, want, tmpl.CapabilityCategory, name)
	}
}

// An Application pins a v2 definition with @v<n> as it pins a legacy one,
// and loads the Definition as that revision holds it.
func TestAV2DefinitionIsPinnedByRevision(t *testing.T) {
	for _, c := range []struct {
		kind   string
		capTyp types.CapType
	}{{"component", types.TypeComponentDefinition}, {"trait", types.TypeTrait}, {"workflow-step", types.TypeWorkflowStep}} {
		t.Run(c.kind, func(t *testing.T) {
			live := v2Def("thing", `{"type":"`+c.kind+`"}`)
			live.Spec.Body = "now"
			live.Status.LatestRevision = &velacommon.Revision{Name: "thing-v2", Revision: 2}
			old := live.DeepCopy()
			old.Spec.Body = "then"
			rev := func(n int64, d *v2alpha1.Definition) *v1beta1.DefinitionRevision {
				return &v1beta1.DefinitionRevision{
					ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: fmt.Sprintf("thing-v%d", n), Labels: map[string]string{oam.LabelV2DefinitionName: "thing"}},
					Spec:       v1beta1.DefinitionRevisionSpec{Revision: n, DefinitionType: velacommon.DefinitionV2Type, Definition: d},
				}
			}
			cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(live, rev(1, old), rev(2, live.DeepCopy())).Build()
			ctx := oamutil.SetNamespaceInCtx(context.Background(), "default")

			tmpl, err := LoadTemplate(ctx, cli, "thing@v1", c.capTyp, nil)
			require.NoError(t, err)
			require.Equal(t, "then", tmpl.Definition.Spec.Body)

			tmpl, err = LoadTemplate(ctx, cli, "thing", c.capTyp, nil)
			require.NoError(t, err)
			require.Equal(t, "now", tmpl.Definition.Spec.Body)
		})
	}
}
