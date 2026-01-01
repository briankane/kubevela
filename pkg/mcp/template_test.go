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
package mcp

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamcommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
)

const madeShop = `
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: shop, namespace: team-a}
spec:
  template: {name: store, version: %s}
  parameters: {image: %s}
`

func storeVersion(version, extra string) *v1alpha1.ApplicationTemplateRevision {
	return &v1alpha1.ApplicationTemplateRevision{
		ObjectMeta: metav1.ObjectMeta{Name: "store-v" + version, Namespace: "vela-system", Labels: map[string]string{oam.LabelTemplateName: "store"}},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: version, Template: v1alpha1.ApplicationTemplateSpec{
			Requires: v1alpha1.TemplateRequires{Definitions: []v1alpha1.RequiredDefinition{
				{Kind: v1alpha1.DefinitionKindComponent, Name: "webservice"}, {Kind: v1alpha1.DefinitionKindWorkflowStep, Name: "notification"}}},
			Files: map[string]string{"template.cue": `parameter: image: string
output: components: [{name: "shop", type: "webservice", properties: image: parameter.image}]
` + extra}}},
	}
}

var _ = Describe("an Application made from a template", func() {
	var h *harness
	doc := func(version, image string) string { return fmt.Sprintf(madeShop, version, image) }
	running := func() []client.Object {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team-a", Generation: 1},
			Spec:   v1beta1.ApplicationSpec{Template: &v1beta1.ApplicationTemplateRef{Name: "store", Version: "1.0.0"}, Parameters: raw(`{"image":"nginx:1.26"}`)},
			Status: oamcommon.AppStatus{LatestRevision: &oamcommon.Revision{Name: "shop-v1", Revision: 1}}}
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "shop-v1", Namespace: "team-a"}}
		rev.Spec.Application = *app.DeepCopy()
		rev.Spec.Application.Spec.Components = []oamcommon.ApplicationComponent{{Name: "shop", Type: "webservice", Properties: raw(`{"image":"nginx:1.26"}`)}}
		return []client.Object{app, rev}
	}
	start := func(objs ...client.Object) {
		h = startHarness(writeOptions(), append(append(platformFixtures(), objs...), storeVersion("1.0.0", ""), storeVersion("1.1.0", ""),
			&v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Name: "notification", Namespace: "vela-system"},
				Spec: v1beta1.WorkflowStepDefinitionSpec{Schematic: &oamcommon.Schematic{CUE: &oamcommon.CUE{Template: "parameter: {}"}}}},
			storeVersion("2.0.0", `output: workflow: steps: [{name: "tell", type: "notification"}]`))...)
	}
	AfterEach(func() { h.close() })

	It("is shown as it runs, with the template it is written as", func() {
		start(running()...)
		var got GetApplicationOutput
		Expect(h.call("get_application", map[string]any{"namespace": "team-a", "name": "shop"}, &got).IsError).To(BeFalse())
		Expect(got.Components).To(Equal([]ComponentRef{{Name: "shop", Type: "webservice"}}))
		Expect(got.Spec.Components).To(HaveLen(1))
		Expect(got.Spec.Template).To(Equal(&TemplateSpec{Name: "store", Version: "1.0.0", Parameters: map[string]any{"image": "nginx:1.26"}}))

		var list ListApplicationsOutput
		h.call("list_applications", map[string]any{"namespace": "team-a"}, &list)
		Expect(list.Applications[0].Components).To(HaveLen(1))
	})

	It("counts among a definition's consumers", func() {
		start(running()...)
		var got ExplainDefinitionOutput
		Expect(h.call("explain_definition", map[string]any{"type": "component", "name": "webservice"}, &got).IsError).To(BeFalse())
		Expect(got.Consumers.Applications).To(ContainElement("team-a/shop"))
	})

	It("renders in a dry run", func() {
		start()
		var got DryRunOutput
		res := h.call("dryrun_application", map[string]any{"application": doc("1.0.0", "nginx:1.27")}, &got)
		Expect(res.IsError).To(BeFalse(), "%v", res.Content)
		Expect(got.Components).To(HaveLen(1))
		Expect(got.Resources).NotTo(BeEmpty())
	})

	It("shows in a diff what the template makes, and holds a direct write to it", func() {
		start(running()...)
		var d DiffOutput
		res := h.call("diff_application", map[string]any{"application": doc("1.0.0", "nginx:1.27")}, &d)
		Expect(res.IsError).To(BeFalse(), "%v", res.Content)
		Expect(d.ChangeSet.ComponentsRemoved).To(BeEmpty())
		Expect(d.ChangeSet.ComponentsChanged).To(Equal([]string{"shop"}))
		Expect(d.ChangeSet.Resources).To(HaveLen(1))

		// A step the diff cannot see into is refused, as one written in the document is.
		res = h.call("diff_application", map[string]any{"application": doc("2.0.0", "nginx:1.26")}, &d)
		Expect(res.IsError).To(BeFalse(), toJSON(res.Content))
		Expect(d.ChangeSet.WorkflowChanged).To(BeTrue())
		var out ApplyOutput
		res = h.call("apply_application", map[string]any{"application": doc("2.0.0", "nginx:1.26"), "token": d.Token, "mode": ModeDirect}, &out)
		Expect(out.Applied).To(BeFalse())
		Expect(errorText(res)).To(ContainSubstring("the workflow runs notification"))
	})

	It("is committed as it is written, a new version that renders the same included", func() {
		start(running()...)
		var d DiffOutput
		h.call("diff_application", map[string]any{"application": doc("1.1.0", "nginx:1.26")}, &d)
		Expect(d.ChangeSet.Resources).To(BeEmpty())
		Expect(d.ChangeSet.TemplateChanged).To(BeTrue())
		var out ApplyOutput
		res := h.call("apply_application", map[string]any{"application": doc("1.1.0", "nginx:1.26"), "token": d.Token, "mode": ModeGitOps}, &out)
		Expect(res.IsError).To(BeFalse(), "%v", res.Content)
		Expect(out.YAML).To(ContainSubstring("version: 1.1.0"))
		Expect(out.YAML).NotTo(ContainSubstring("components"))
	})
})
