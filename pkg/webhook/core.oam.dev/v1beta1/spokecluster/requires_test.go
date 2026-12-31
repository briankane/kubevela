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
	"k8s.io/apimachinery/pkg/runtime"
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

	It("stays with the shared infrastructure it was made with", func() {
		ask := func(was, is map[string]v1beta1.SharedInfrastructureReference, annotations map[string]string) admission.Response {
			old, next := validKubeconfigSpoke(), validKubeconfigSpoke()
			old.Spec.Shared, next.Spec.Shared, next.Annotations = was, is, annotations
			req := newSpokeClusterRequest(next, admissionv1.Update)
			var err error
			req.OldObject.Raw, err = json.Marshal(old)
			gomega.Expect(err).NotTo(gomega.HaveOccurred())
			return (&ValidatingHandler{Decoder: decoder, Client: fake.NewClientBuilder().WithScheme(testScheme).Build()}).Handle(context.Background(), req)
		}
		blue, green := map[string]v1beta1.SharedInfrastructureReference{"network": {Name: "blue"}}, map[string]v1beta1.SharedInfrastructureReference{"network": {Name: "green"}}
		resp := ask(blue, green, nil)
		gomega.Expect(resp.Allowed).To(gomega.BeFalse())
		gomega.Expect(resp.Result.Message).To(gomega.ContainSubstring("shared.network: a cluster stays with the shared infrastructure it was made with"))
		resp = ask(blue, green, map[string]string{v1beta1.AnnotationBreakRequirements: "true"})
		gomega.Expect(resp.Allowed).To(gomega.BeTrue())
		gomega.Expect(resp.Warnings).To(gomega.ContainElement(gomega.ContainSubstring("shared.network")))
		gomega.Expect(ask(nil, green, nil).Allowed).To(gomega.BeTrue())
		gomega.Expect(ask(blue, nil, nil).Allowed).To(gomega.BeTrue())
	})

	It("goes with its Namespace", func() {
		gomega.Expect(ask(admissionv1.Delete, clusterrequires.NamespaceController, same).Allowed).To(gomega.BeTrue())
	})
})

var _ = Describe("a SpokeCluster that made itself", func() {
	ask := func(pool string, change func(sc *v1beta1.SpokeCluster)) admission.Response {
		was := provisioned()
		was.Labels = map[string]string{}
		if pool != "" {
			was.Labels[v1beta1.LabelClusterPool] = pool
		}
		was.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "std"}
		was.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: "std", Revision: "std-v1.0.0"}
		was.Status.Connection = v1beta1.ConnectionStateConnected
		was.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "eks", Stage: v1beta1.ClusterPlaneProvision, Revision: "eks-v1.0.0",
			Given: &runtime.RawExtension{Raw: []byte(`{"nodes":1,"cidr":"10.0.0.0/16"}`)}}}
		plane := func(name string, spec v1beta1.ClusterPlaneSpec) *v1beta1.ClusterPlaneRevision {
			return &v1beta1.ClusterPlaneRevision{ObjectMeta: metav1.ObjectMeta{Namespace: was.Namespace, Name: name + "-v1.0.0"}, Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Plane: spec}}
		}
		blueprint := func(name string, planes ...string) *v1beta1.ClusterBlueprintRevision {
			out := &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: was.Namespace, Name: name + "-v1.0.0"}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0"}}
			for _, p := range planes {
				out.Spec.Blueprint.Planes = append(out.Spec.Blueprint.Planes, v1beta1.ClusterBlueprintPlane{Name: p, Ref: v1beta1.BlueprintReference{Name: p, Revision: p + "-v1.0.0"}})
			}
			return out
		}
		next := was.DeepCopy()
		change(next)
		next.Status = v1beta1.SpokeClusterStatus{}
		req := newSpokeClusterRequest(next, admissionv1.Update)
		var err error
		req.OldObject.Raw, err = json.Marshal(was)
		gomega.Expect(err).NotTo(gomega.HaveOccurred())
		return (&ValidatingHandler{Decoder: decoder, Client: fake.NewClientBuilder().WithScheme(testScheme).WithObjects(was,
			plane("eks", v1beta1.ClusterPlaneSpec{Stage: v1beta1.ClusterPlaneProvision, Parameter: "nodes: *1 | int\ncidr: *\"10.0.0.0/16\" | string", InPlace: &v1beta1.ClusterPlaneInPlace{Parameters: []string{"nodes"}}}),
			plane("gke", v1beta1.ClusterPlaneSpec{Stage: v1beta1.ClusterPlaneProvision}), plane("mon", v1beta1.ClusterPlaneSpec{Parameter: "level?: string"}),
			blueprint("std", "eks", "mon"), blueprint("other", "gke"),
		).Build()}).Handle(context.Background(), req)
	}
	with := func(properties string) func(sc *v1beta1.SpokeCluster) {
		return func(sc *v1beta1.SpokeCluster) { sc.Spec.Properties = &runtime.RawExtension{Raw: []byte(properties)} }
	}

	DescribeTable("can be changed in place", func(change func(sc *v1beta1.SpokeCluster)) {
		resp := ask("", change)
		gomega.Expect(resp.Allowed).To(gomega.BeTrue(), "response: %+v", resp.Result)
	},
		Entry("where the plane says so", with(`{"eks":{"nodes":3}}`)),
		Entry("in what goes on it", with(`{"mon":{"level":"debug"}}`)),
		Entry("by saying what it is already", with(`{"eks":{"cidr":"10.0.0.0/16"}}`)),
	)

	DescribeTable("is not changed where that takes a new cluster", func(change func(sc *v1beta1.SpokeCluster), says string) {
		resp := ask("", change)
		gomega.Expect(resp.Allowed).To(gomega.BeFalse())
		gomega.Expect(resp.Result.Message).To(gomega.ContainSubstring("this change needs a new cluster: " + says))
		gomega.Expect(ask("web", change).Allowed).To(gomega.BeTrue(), "its pool makes one")
	},
		Entry("another value", with(`{"eks":{"cidr":"10.9.0.0/16"}}`), "plane eks: cidr can't be changed on an existing cluster"),
		Entry("another blueprint", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Name = "other" }, "plane gke: an existing cluster can't be given another Provision plane"),
	)
})
