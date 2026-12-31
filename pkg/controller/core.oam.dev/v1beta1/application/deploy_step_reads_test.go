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

package application

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/util"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
)

// shippedDefinition reads a chart definition into obj, in vela-system.
func shippedDefinition(file string, obj client.Object) {
	b, err := os.ReadFile("../../../../../charts/vela-core/definitions/" + file)
	Expect(err).Should(BeNil())
	var kept []string
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.Contains(line, "{{") {
			kept = append(kept, line)
		}
	}
	Expect(yaml.Unmarshal([]byte(strings.Join(kept, "\n")), obj)).Should(Succeed())
	obj.SetNamespace(types.DefaultKubeVelaNS)
}

var _ = Describe("A component read inside a deploy step", func() {
	ctx := context.Background()
	const ns = "deploy-step-reads"

	BeforeEach(func() {
		Expect(utilfeature.DefaultMutableFeatureGate.Set(fmt.Sprintf("%s=true", features.EnableCelExpressions))).Should(Succeed())
		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})).
			Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		k8sObjects := &v1beta1.ComponentDefinition{}
		shippedDefinition("k8s-objects.yaml", k8sObjects)
		Expect(k8sClient.Create(ctx, k8sObjects)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		deploy := &v1beta1.WorkflowStepDefinition{}
		shippedDefinition("deploy.yaml", deploy)
		Expect(k8sClient.Create(ctx, deploy)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
	})

	It("is placed by deploy-components as by deploy", func() {
		def := &v1beta1.WorkflowStepDefinition{}
		shippedDefinition("deploy-components.yaml", def)
		Expect(k8sClient.Create(ctx, def)).Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		deployed := func(name, topology string) *v1beta1.Application {
			app := &v1beta1.Application{
				ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
				Spec: v1beta1.ApplicationSpec{
					Components: []common.ApplicationComponent{{Name: "db", Type: "k8s-objects", Properties: &runtime.RawExtension{Raw: []byte(
						`{"objects":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"` + name + `-db"}}]}`)}}},
					Policies: []v1beta1.AppPolicy{{Name: "here", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(topology)}}},
					Workflow: &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{{
						WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: "deploy", Type: "deploy-components",
							Properties: &runtime.RawExtension{Raw: []byte(`{"components":[{"name":"db","policies":["here"]}]}`)}},
					}}},
				},
			}
			Expect(k8sClient.Create(ctx, app)).Should(Succeed())
			return app
		}
		app := deployed("one-by-one", `{"clusters":["local"]}`)
		Eventually(waitAppRunning(ctx, app), 30*time.Second, 300*time.Millisecond).Should(Succeed())
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "one-by-one-db"}, &corev1.ConfigMap{})).Should(Succeed())

		// What its topology says of a component counts, here that it can't be kept to.
		app = deployed("by-its-topology", `{"clusters":["local"],"components":[{"name":"db","minClusters":1}]}`)
		Eventually(func() string {
			_ = waitAppRunning(ctx, app)()
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(app), app); err != nil || app.Status.Workflow == nil || len(app.Status.Workflow.Steps) == 0 {
				return ""
			}
			return app.Status.Workflow.Steps[0].Message
		}, 30*time.Second, 300*time.Millisecond).Should(ContainSubstring("minClusters, maxClusters and components go with clusterLabelSelector"))
	})

	AfterEach(func() {
		Expect(utilfeature.DefaultMutableFeatureGate.Set(fmt.Sprintf("%s=false", features.EnableCelExpressions))).Should(Succeed())
	})

	// The reader copies an annotation the producer carries live, which the
	// Application never set, so only a new render of the reader can pick up a
	// change to it.
	It("is rendered again when the workflow restarts, as without the step", func() {
		app := &v1beta1.Application{
			ObjectMeta: metav1.ObjectMeta{Name: "explicit", Namespace: ns,
				Annotations: map[string]string{oam.AnnotationCelExpressions: "true"}},
			Spec: v1beta1.ApplicationSpec{
				Components: []common.ApplicationComponent{
					{Name: "db", Type: "k8s-objects", Properties: &runtime.RawExtension{Raw: []byte(
						`{"objects":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"explicit-db"},"data":{"k":"v"}}]}`)}},
					{Name: "reader", Type: "k8s-objects", Properties: &runtime.RawExtension{Raw: []byte(
						`{"objects":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"explicit-reader"},` +
							`"data":{"host":"$(component.db.output.metadata.annotations[\"example.com/host\"])"}}]}`)}},
				},
				Workflow: &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{{
					WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: "deploy", Type: "deploy",
						Properties: &runtime.RawExtension{Raw: []byte(`{"policies":[]}`)}},
				}}},
			},
		}
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())

		annotate := func(host string) {
			Eventually(func() error {
				cm := &corev1.ConfigMap{}
				if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "explicit-db"}, cm); err != nil {
					_ = waitAppRunning(ctx, app)()
					return err
				}
				cm.SetAnnotations(map[string]string{"example.com/host": host})
				return k8sClient.Update(ctx, cm)
			}, 30*time.Second, 300*time.Millisecond).Should(Succeed())
		}
		readerHost := func() string {
			cm := &corev1.ConfigMap{}
			if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "explicit-reader"}, cm); err != nil {
				return ""
			}
			return cm.Data["host"]
		}

		annotate("db-1")
		Eventually(waitAppRunning(ctx, app), 60*time.Second, 300*time.Millisecond).Should(BeNil())
		Expect(readerHost()).Should(Equal("db-1"))

		annotate("db-2")
		got := &v1beta1.Application{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), got)).Should(Succeed())
		time.Sleep(1100 * time.Millisecond) // a restart must come after the run started, which is kept to the second
		got.Status.WorkflowRestartScheduledAt = &metav1.Time{Time: time.Now()}
		Expect(k8sClient.Status().Update(ctx, got)).Should(Succeed())

		Eventually(func() string {
			_ = waitAppRunning(ctx, app)()
			return readerHost()
		}, 30*time.Second, 300*time.Millisecond).Should(Equal("db-2"))
	})

	It("lets a component that reads a reader go on", func() {
		object := func(name, from string) *runtime.RawExtension {
			return &runtime.RawExtension{Raw: []byte(fmt.Sprintf(
				`{"objects":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"chain-%s"},"data":{"v":"%s"}}]}`, name, from))}
		}
		app := &v1beta1.Application{
			ObjectMeta: metav1.ObjectMeta{Name: "chain", Namespace: ns, Annotations: map[string]string{oam.AnnotationCelExpressions: "true"}},
			Spec: v1beta1.ApplicationSpec{
				Components: []common.ApplicationComponent{
					{Name: "first", Type: "k8s-objects", Properties: object("first", "one")},
					{Name: "second", Type: "k8s-objects", Properties: object("second", "$(component.first.output.data.v)-two")},
					{Name: "third", Type: "k8s-objects", Properties: object("third", "$(component.second.output.data.v)-three")},
				},
				Workflow: &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{{
					WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: "deploy", Type: "deploy", Properties: &runtime.RawExtension{Raw: []byte(`{"policies":[]}`)}},
				}}},
			},
		}
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		Eventually(waitAppRunning(ctx, app), 20*time.Second, 300*time.Millisecond).Should(BeNil())
		cm := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "chain-third"}, cm)).Should(Succeed())
		Expect(cm.Data["v"]).Should(Equal("one-two-three"))
	})

	It("gives a component every place of another, in each place of its own", func() {
		for _, n := range []string{ns + "-a", ns + "-b"} {
			Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: n}})).
				Should(SatisfyAny(BeNil(), &util.AlreadyExistMatcher{}))
		}
		topology := func(name string) v1beta1.AppPolicy {
			return v1beta1.AppPolicy{Name: name, Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(
				fmt.Sprintf(`{"clusters":["local"],"namespace":"%s-%s"}`, ns, name))}}
		}
		app := &v1beta1.Application{
			ObjectMeta: metav1.ObjectMeta{Name: "every", Namespace: ns, Annotations: map[string]string{oam.AnnotationCelExpressions: "true"}},
			Spec: v1beta1.ApplicationSpec{
				Components: []common.ApplicationComponent{
					{Name: "db", Type: "k8s-objects", Properties: &runtime.RawExtension{Raw: []byte(
						`{"objects":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"every-db"},"data":{"k":"v"}}]}`)}},
					{Name: "reader", Type: "k8s-objects", Properties: &runtime.RawExtension{Raw: []byte(
						`{"objects":[{"apiVersion":"v1","kind":"ConfigMap","metadata":{"name":"every-reader"},` +
							`"data":{"places":"$(component.db.placements().map(p, p.output.metadata.namespace).join(\",\"))"}}]}`)}},
				},
				Policies: []v1beta1.AppPolicy{topology("a"), topology("b")},
				Workflow: &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{{
					WorkflowStepBase: wfTypesv1alpha1.WorkflowStepBase{Name: "deploy", Type: "deploy", Properties: &runtime.RawExtension{Raw: []byte(`{"policies":["a","b"]}`)}},
				}}},
			},
		}
		Expect(k8sClient.Create(ctx, app)).Should(Succeed())
		Eventually(waitAppRunning(ctx, app), 30*time.Second, 300*time.Millisecond).Should(BeNil())
		for _, n := range []string{ns + "-a", ns + "-b"} {
			cm := &corev1.ConfigMap{}
			Expect(k8sClient.Get(ctx, client.ObjectKey{Namespace: n, Name: "every-reader"}, cm)).Should(Succeed())
			Expect(cm.Data["places"]).Should(Equal(ns + "-a," + ns + "-b"))
		}
		got := &v1beta1.Application{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(app), got)).Should(Succeed())
		Expect(got.Status.ReadPlaces).Should(Equal([]common.ComponentPlaces{{Component: "db", Places: []common.ComponentPlace{
			{Cluster: "local", Namespace: ns + "-a"}, {Cluster: "local", Namespace: ns + "-b"}}}}))
	})
})
