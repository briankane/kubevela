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

package e2e_tenancy_test

import (
	"fmt"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var _ = Describe("Applications where no project answers for them", Ordered, ContinueOnFailure, func() {
	const (
		tenant  = "e2e-held"
		outside = "e2e-held-outside"
		note    = "e2e-note"
		gaps    = 8
	)
	home := access.TenantNamespace(tenant)
	dev := rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "dev@e2e-held"}
	namespaceOf := func(name string) *corev1.Namespace {
		return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}}
	}
	project := func(name string, spec v1alpha1.ProjectSpec) *v1alpha1.Project {
		spec.Members = []v1alpha1.Member{{Subject: dev, Role: v1alpha1.ProjectRole("developer")}}
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: home, Name: name}, Spec: spec}
	}
	ready := func(p *v1alpha1.Project) {
		Eventually(condition(p, func() []metav1.Condition { return p.Status.Conditions }, "Ready"), time.Minute).Should(Equal(metav1.ConditionTrue))
	}
	configMap := func(c client.Client, ns, name string) func() error {
		return func() error { return c.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, &corev1.ConfigMap{}) }
	}
	// remove deletes every Application the specs may have left, before the projects that hold them.
	remove := func() {
		var apps v1beta1.ApplicationList
		Expect(hub.List(ctx, &apps)).Should(Succeed())
		for i := range apps.Items {
			if strings.HasPrefix(apps.Items[i].Namespace, "e2e-held") {
				Expect(client.IgnoreNotFound(hub.Delete(ctx, &apps.Items[i]))).Should(Succeed())
			}
		}
		Eventually(func(g Gomega) {
			g.Expect(hub.List(ctx, &apps)).Should(Succeed())
			for _, a := range apps.Items {
				g.Expect(a.Namespace).ShouldNot(HavePrefix("e2e-held"))
			}
		}, 2*time.Minute).Should(Succeed())
		_ = hub.DeleteAllOf(ctx, &v1alpha1.Project{}, client.InNamespace(home))
		_ = hub.Delete(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tenant}})
		Eventually(func() bool {
			return apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Name: tenant}, &v1alpha1.Tenant{}))
		}, 2*time.Minute).Should(BeTrue())
		freeNames(tenant)
		for _, c := range []client.Client{hub, spoke} {
			var all corev1.NamespaceList
			Expect(c.List(ctx, &all)).Should(Succeed())
			for i := range all.Items {
				if strings.HasPrefix(all.Items[i].Name, "e2e-held") {
					_ = c.Delete(ctx, &all.Items[i])
				}
			}
			Eventually(func(g Gomega) {
				g.Expect(c.List(ctx, &all)).Should(Succeed())
				for _, n := range all.Items {
					g.Expect(n.Name).ShouldNot(HavePrefix("e2e-held"))
				}
			}, 3*time.Minute).Should(Succeed())
		}
		_ = hub.Delete(ctx, &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: note}})
	}

	BeforeAll(func() {
		remove()
		def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: note}}
		def.Spec.Workload.Definition.APIVersion, def.Spec.Workload.Definition.Kind = "v1", "ConfigMap"
		def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name}
outputs: second: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "\(context.name)-second"}
parameter: {}`}}
		Expect(hub.Create(ctx, def)).Should(Succeed())
		Expect(hub.Create(ctx, namespaceOf(outside))).Should(Succeed())
		Expect(hub.Create(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tenant}, Spec: v1alpha1.TenantSpec{
			Grants:              []string{"vela:definitions:standard"},
			AllowedDestinations: []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{tenant + "-*"}}}}})).Should(Succeed())
		Eventually(func() error { return hub.Get(ctx, client.ObjectKey{Name: home}, namespaceOf("")) }, time.Minute).Should(Succeed())
	})
	AfterAll(remove)

	// race writes an Application placed outside its project as its developer, from before the project's people are bound
	// until its project is ready, and returns the namespaces where one was admitted.
	race := func(prefix string, prepare func(i int) *v1alpha1.Project, ns func(i int) string) []string {
		var admitted []string
		for i := 0; i < gaps; i++ {
			p := prepare(i)
			Expect(hub.Create(ctx, p)).Should(Succeed())
			name := fmt.Sprintf("%s-%d", prefix, i)
			var err error
			for end := time.Now().Add(time.Minute); time.Now().Before(end); {
				err = as(dev.Name).Create(ctx, app(ns(i), name, note, topology("local", outside)))
				if err == nil {
					admitted = append(admitted, ns(i))
					break
				}
				if strings.Contains(err.Error(), "may not deploy") || strings.Contains(err.Error(), "allowed:") {
					break
				}
			}
			GinkgoWriter.Printf("%s: %v\n", name, err)
		}
		return admitted
	}

	It("checks an Application written while its project is being set up", func() {
		admitted := race("early", func(i int) *v1alpha1.Project { return project(fmt.Sprintf("gap%d", i), v1alpha1.ProjectSpec{}) },
			func(i int) string { return fmt.Sprintf("%s-gap%d", tenant, i) })
		if len(admitted) > 0 {
			Eventually(func() int {
				var cms corev1.ConfigMapList
				_ = hub.List(ctx, &cms, client.InNamespace(outside))
				return len(cms.Items)
			}, 30*time.Second).Should(BeNumerically(">", 0))
			var cms corev1.ConfigMapList
			Expect(hub.List(ctx, &cms, client.InNamespace(outside))).Should(Succeed())
			for _, cm := range cms.Items {
				GinkgoWriter.Printf("outside every project: %s\n", cm.Name)
			}
		}
		Expect(admitted).Should(BeEmpty(), "admitted with a destination its project does not hold")
	})

	It("checks one written while its project is adopting the namespace", func() {
		admitted := race("adopted", func(i int) *v1alpha1.Project {
			ns := fmt.Sprintf("e2e-held-old%d", i)
			Expect(hub.Create(ctx, namespaceOf(ns))).Should(Succeed())
			return project(fmt.Sprintf("old%d", i), v1alpha1.ProjectSpec{Namespace: ns})
		}, func(i int) string { return fmt.Sprintf("e2e-held-old%d", i) })
		Expect(admitted).Should(BeEmpty(), "admitted with a destination its project does not hold")
	})

	It("stops applying what is in a removed project's namespace, and leaves it running", func() {
		p, ns := project("gone", v1alpha1.ProjectSpec{}), tenant+"-gone"
		Expect(hub.Create(ctx, p)).Should(Succeed())
		ready(p)
		a := app(ns, "stays", note)
		Expect(hub.Create(ctx, a)).Should(Succeed())
		key := client.ObjectKeyFromObject(a)
		Eventually(func(g Gomega) {
			g.Expect(hub.Get(ctx, key, a)).Should(Succeed())
			g.Expect(string(a.Status.Phase)).Should(Equal("running"))
		}, 2*time.Minute).Should(Succeed())

		Expect(hub.Delete(ctx, p)).Should(Succeed())
		Eventually(func(g Gomega) {
			n := namespaceOf("")
			g.Expect(hub.Get(ctx, client.ObjectKey{Name: ns}, n)).Should(Succeed())
			g.Expect(n.Labels).Should(HaveKeyWithValue(tenancy.LabelRetired, "true"))
			g.Expect(allowed(access.ProjectSubject(ns, nil), ns, "create", "", "configmaps", "stays")).Should(BeFalse(), "the project's identity writes nothing now")
		}, time.Minute).Should(Succeed())
		Expect(hub.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "stays"}})).Should(Succeed())
		edit(a, key, func() { metav1.SetMetaDataAnnotation(&a.ObjectMeta, oam.AnnotationPublishVersion, "v2") })

		Consistently(func() bool { return apierrors.IsNotFound(configMap(hub, ns, "stays")()) }, 30*time.Second, time.Second).
			Should(BeTrue(), "applied for a project that is gone")
		Eventually(func(g Gomega) {
			g.Expect(hub.Get(ctx, key, a)).Should(Succeed())
			g.Expect(a.Status.GetCondition("NamespaceHeld").Message).Should(ContainSubstring("is retired"))
		}, time.Minute).Should(Succeed())
		Expect(configMap(hub, ns, "stays-second")()).Should(Succeed(), "what it deployed keeps running")

		Expect(hub.Delete(ctx, a)).Should(Succeed())
		Eventually(func() bool { return apierrors.IsNotFound(hub.Get(ctx, key, a)) }, time.Minute).Should(BeTrue(), "it can still be deleted")
		Expect(apierrors.IsNotFound(configMap(hub, ns, "stays-second")())).Should(BeTrue(), "and what it deployed goes with it")
	})

	It("applies it again once a project adopts the namespace", func() {
		p, ns := project("back", v1alpha1.ProjectSpec{}), tenant+"-back"
		Expect(hub.Create(ctx, p)).Should(Succeed())
		ready(p)
		a := app(ns, "returns", note)
		Expect(hub.Create(ctx, a)).Should(Succeed())
		Eventually(configMap(hub, ns, "returns"), 2*time.Minute).Should(Succeed())
		Expect(hub.Delete(ctx, p)).Should(Succeed())
		Eventually(func(g Gomega) {
			n := namespaceOf("")
			g.Expect(hub.Get(ctx, client.ObjectKey{Name: ns}, n)).Should(Succeed())
			g.Expect(n.Labels).Should(HaveKeyWithValue(tenancy.LabelRetired, "true"))
		}, time.Minute).Should(Succeed())
		edit(a, client.ObjectKeyFromObject(a), func() { metav1.SetMetaDataAnnotation(&a.ObjectMeta, oam.AnnotationPublishVersion, "v2") })
		Expect(hub.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "returns"}})).Should(Succeed())

		again := project("again", v1alpha1.ProjectSpec{Namespace: ns})
		Expect(hub.Create(ctx, again)).Should(Succeed())
		ready(again)
		Eventually(configMap(hub, ns, "returns"), 3*time.Minute).Should(Succeed())
	})

	It("refuses an old clusterSelector beside an environment, which goes unread", func() {
		p := project("wide", v1alpha1.ProjectSpec{Environments: []v1alpha1.ProjectEnvironment{{Name: "prod", Clusters: []string{"local", spokeName}}}})
		Expect(hub.Create(ctx, p)).Should(Succeed())
		ready(p)
		ns := tenant + "-wide"
		where := v1beta1.AppPolicy{Name: "where", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(`{"environment":"prod","clusterSelector":{"region":"mars"}}`)}}
		err := hub.Create(ctx, app(ns, "picky", note, where))
		if err == nil {
			Eventually(configMap(hub, ns+"-prod", "picky"), time.Minute).Should(Succeed())
			Eventually(configMap(spoke, ns+"-prod", "picky"), time.Minute).Should(Succeed())
			Fail("no cluster is region mars, and it went to both of the environment's")
		}
		Expect(err.Error()).Should(ContainSubstring("clusterLabelSelector"))
	})
})
