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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var _ = Describe("Removing a project under Delete", Ordered, func() {
	const (
		tenant = "e2e-going"
		ns     = tenant + "-app"
		held   = "e2e.oam.dev/held"
	)
	home := access.TenantNamespace(tenant)
	project := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: home, Name: "app"}}
	key := func(name string) client.ObjectKey { return client.ObjectKey{Namespace: ns, Name: name} }
	gone := func(c client.Client, k client.ObjectKey, o client.Object) func() bool {
		return func() bool { return apierrors.IsNotFound(c.Get(ctx, k, o)) }
	}
	letGo := func() {
		a := &v1beta1.Application{}
		if hub.Get(ctx, key("held"), a) == nil && controllerutil.RemoveFinalizer(a, held) {
			_ = hub.Update(ctx, a)
		}
	}
	clean := func() {
		Eventually(func(g Gomega) {
			letGo()
			g.Expect(apierrors.IsNotFound(hub.Delete(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tenant}}))).Should(BeTrue())
			g.Expect(apierrors.IsNotFound(hub.Get(ctx, client.ObjectKey{Name: ns}, &corev1.Namespace{}))).Should(BeTrue())
		}, 3*time.Minute).Should(Succeed())
		freeNames(tenant)
		_ = hub.Delete(ctx, &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: tenant}})
		_ = spoke.Delete(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})
		Eventually(gone(spoke, client.ObjectKey{Name: ns}, &corev1.Namespace{}), 2*time.Minute).Should(BeTrue())
	}

	BeforeAll(func() {
		clean()
		def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: tenant}}
		def.Spec.Workload.Definition.APIVersion, def.Spec.Workload.Definition.Kind = "v1", "ConfigMap"
		def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name}
parameter: {}`}}
		Expect(hub.Create(ctx, def)).Should(Succeed())
		Expect(hub.Create(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tenant}, Spec: v1alpha1.TenantSpec{DeletionPolicy: v1alpha1.DeletionPolicyDelete,
			Admins:              []v1alpha1.TenantAdmin{{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "lead@" + tenant}}},
			AllowedDestinations: []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{tenant + "-*"}}}}})).Should(Succeed())
		Eventually(func() error { return hub.Get(ctx, client.ObjectKey{Name: home}, &corev1.Namespace{}) }, time.Minute).Should(Succeed())
		p := project.DeepCopy()
		p.Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{ns}}}
		Expect(hub.Create(ctx, p)).Should(Succeed())
		Eventually(condition(p, func() []metav1.Condition { return p.Status.Conditions }, "Ready"), time.Minute).Should(Equal(metav1.ConditionTrue))
		first, second := app(ns, "remote", tenant, topology(spokeName, ns)), app(ns, "held", tenant, topology(spokeName, ns))
		second.Finalizers = []string{held}
		Eventually(func() error { return client.IgnoreAlreadyExists(hub.Create(ctx, first)) }, time.Minute).Should(Succeed())
		Expect(hub.Create(ctx, second)).Should(Succeed())
		for _, name := range []string{"remote", "held"} {
			Eventually(func() error { return spoke.Get(ctx, key(name), &corev1.ConfigMap{}) }, 2*time.Minute).Should(Succeed())
		}
	})
	AfterAll(clean)

	It("has its Applications remove themselves first, and waits for each", func() {
		Expect(as("lead@"+tenant).Delete(ctx, project.DeepCopy())).Should(Succeed())
		for _, name := range []string{"remote", "held"} {
			Eventually(gone(spoke, key(name), &corev1.ConfigMap{}), 2*time.Minute).Should(BeTrue(), "what it deployed goes")
		}
		Eventually(gone(hub, key("remote"), &v1beta1.Application{}), time.Minute).Should(BeTrue())
		Eventually(func(g Gomega) {
			p := &v1alpha1.Project{}
			g.Expect(hub.Get(ctx, client.ObjectKeyFromObject(project), p)).Should(Succeed())
			c := meta.FindStatusCondition(p.Status.Conditions, "Ready")
			g.Expect(c).ShouldNot(BeNil())
			g.Expect(c.Reason).Should(Equal("WaitingForApplications"))
			g.Expect(c.Message).Should(HaveSuffix(": " + ns + "/held"))
		}, time.Minute).Should(Succeed())
		kept := &corev1.Namespace{}
		Expect(hub.Get(ctx, client.ObjectKey{Name: ns}, kept)).Should(Succeed())
		Expect(kept.DeletionTimestamp).Should(BeNil())
		for _, c := range []client.Client{hub, spoke} {
			bound := &rbacv1.RoleBindingList{}
			Expect(c.List(ctx, bound, client.InNamespace(ns), client.MatchingLabels{tenancy.LabelManaged: "true"})).Should(Succeed())
			Expect(bound.Items).ShouldNot(BeEmpty(), "its rights stay until then")
		}
	})

	It("takes no new Application meanwhile", func() {
		Expect(hub.Create(ctx, app(ns, "late", tenant))).Should(MatchError(ContainSubstring("project " + tenant + "/app is being removed")))
	})

	It("goes once they have", func() {
		letGo()
		Eventually(gone(hub, client.ObjectKeyFromObject(project), &v1alpha1.Project{}), time.Minute).Should(BeTrue())
		Eventually(gone(hub, client.ObjectKey{Name: ns}, &corev1.Namespace{}), 2*time.Minute).Should(BeTrue())
	})
})
