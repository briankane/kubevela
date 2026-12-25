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

package spokecluster

import (
	"context"
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"
	admissionv1 "k8s.io/api/admission/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

var _ = Describe("a SpokeCluster that others require", func() {
	const refused = "app requires data ^1.0. Annotate it with cluster.oam.dev/break-requirements: \"true\""

	provider := func() *v1beta1.SpokeCluster {
		sc := validKubeconfigSpoke()
		sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "data"}
		sc.Status.DispatchedRevision = "data-v1.2.0"
		return sc
	}
	ask := func(op admissionv1.Operation, who string, change func(sc *v1beta1.SpokeCluster)) admission.Response {
		was := provider()
		app := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: was.Namespace, Name: "app"}}
		app.Status.DispatchedRevision = "app-v1.0.0"
		app.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "db", Revision: "app-v1.0.0", Blueprint: "data", Version: "^1.0", Use: v1beta1.RequireOne,
			Clusters: []v1beta1.SpokeRequiredCluster{{Name: was.Name}}}}
		next := was.DeepCopy()
		change(next)
		if op == admissionv1.Delete {
			was = next
		}
		req := newSpokeClusterRequest(next, op)
		raw, err := json.Marshal(was)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		req.OldObject.Raw, req.UserInfo.Username = raw, who
		h := &ValidatingHandler{Decoder: decoder, Client: fake.NewClientBuilder().WithScheme(testScheme).WithObjects(was, app).Build()}
		return h.Handle(context.Background(), req)
	}
	same := func(*v1beta1.SpokeCluster) {}
	annotated := func(change func(sc *v1beta1.SpokeCluster)) func(sc *v1beta1.SpokeCluster) {
		return func(sc *v1beta1.SpokeCluster) {
			change(sc)
			sc.Annotations = map[string]string{v1beta1.AnnotationBreakRequirements: "true"}
		}
	}
	follow := func(name, revision string) func(sc *v1beta1.SpokeCluster) {
		return func(sc *v1beta1.SpokeCluster) {
			sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: name, Revision: revision}
		}
	}

	DescribeTable("is not taken away", func(op admissionv1.Operation, change func(sc *v1beta1.SpokeCluster)) {
		resp := ask(op, "ann", change)
		gomega.Expect(resp.Allowed).To(gomega.BeFalse())
		gomega.Expect(resp.Result.Message).To(gomega.ContainSubstring(refused))
		resp = ask(op, "ann", annotated(change))
		gomega.Expect(resp.Allowed).To(gomega.BeTrue(), "response: %+v", resp.Result)
		gomega.Expect(resp.Warnings).To(gomega.ConsistOf(gomega.ContainSubstring("app requires data ^1.0")))
	},
		Entry("deleted", admissionv1.Delete, same),
		Entry("detached", admissionv1.Update, func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil }),
		Entry("given another blueprint", admissionv1.Update, follow("edge", "")),
		Entry("pinned outside the range", admissionv1.Update, follow("data", "data-v2.0.0")),
	)

	It("may change in what does not matter to them", func() {
		for _, change := range []func(sc *v1beta1.SpokeCluster){follow("data", "data-v1.9.0"), same, func(sc *v1beta1.SpokeCluster) { sc.Labels = map[string]string{"a": "b"} }} {
			resp := ask(admissionv1.Update, "ann", change)
			gomega.Expect(resp.Allowed).To(gomega.BeTrue(), "response: %+v", resp.Result)
			gomega.Expect(resp.Warnings).To(gomega.BeEmpty())
		}
	})

	It("has a name that no shared infrastructure has", func() {
		sc := validKubeconfigSpoke()
		si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: sc.Namespace, Name: sc.Name}}
		h := &ValidatingHandler{Decoder: decoder, Client: fake.NewClientBuilder().WithScheme(testScheme).WithObjects(si).Build()}
		resp := h.Handle(context.Background(), newSpokeClusterRequest(sc, admissionv1.Create))
		gomega.Expect(resp.Allowed).To(gomega.BeFalse())
		gomega.Expect(resp.Result.Message).To(gomega.ContainSubstring("a SharedInfrastructure in this namespace has the name " + sc.Name))
	})

	It("goes with its Namespace", func() {
		gomega.Expect(ask(admissionv1.Delete, clusterrequires.NamespaceController, same).Allowed).To(gomega.BeTrue())
	})
})
