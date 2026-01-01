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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

var _ = Describe("A removed Tenant's name", Ordered, func() {
	const (
		parent = "e2e-names"
		name   = "e2e-names-kid"
	)
	home := client.ObjectKey{Name: access.TenantNamespace(name)}
	secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: home.Name, Name: "db"}}
	tenant := func(n, under, lead string) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: n}, Spec: v1alpha1.TenantSpec{Parent: under,
			Admins: []v1alpha1.TenantAdmin{{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: lead}}}}}
	}
	ready := func(n string) {
		Eventually(func(g Gomega) {
			t := &v1alpha1.Tenant{}
			g.Expect(hub.Get(ctx, client.ObjectKey{Name: n}, t)).Should(Succeed())
			g.Expect(meta.IsStatusConditionTrue(t.Status.Conditions, "Ready")).Should(BeTrue())
		}, time.Minute).Should(Succeed())
	}
	remove := func(n string) {
		Eventually(func(g Gomega) {
			err := hub.Delete(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: n}})
			g.Expect(apierrors.IsNotFound(err)).Should(BeTrue())
		}, 2*time.Minute).Should(Succeed())
	}
	reads := func(who string) error { return as(who).Get(ctx, client.ObjectKeyFromObject(secret), &corev1.Secret{}) }
	clean := func() {
		remove(name)
		remove(parent)
		freeNames(parent)
	}

	BeforeAll(func() {
		clean()
		Expect(hub.Create(ctx, tenant(parent, "", "top@e2e"))).Should(Succeed())
		Expect(hub.Create(ctx, tenant(name, "", "old@e2e"))).Should(Succeed())
		ready(parent)
		ready(name)
		Expect(hub.Create(ctx, secret.DeepCopy())).Should(Succeed())
		Eventually(func() error { return reads("old@e2e") }, time.Minute).Should(Succeed())
		remove(name)
	})
	AfterAll(clean)

	It("is refused to another Tenant's admin, who would have what it left", func() {
		Eventually(func() error { return as("top@e2e").Create(ctx, tenant(name, parent, "top@e2e")) }, 20*time.Second).
			Should(MatchError(ContainSubstring("still holds what the last Tenant named " + name + " left")))
		Expect(apierrors.IsForbidden(reads("top@e2e"))).Should(BeTrue())
		// The controller unbinds a removed Tenant's people just after the Tenant goes.
		Eventually(func() bool { return apierrors.IsForbidden(reads("old@e2e")) }, 30*time.Second).Should(BeTrue())
	})

	It("is a hub admin's to clear, and the new Tenant then has what is there", func() {
		ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: home.Name}}
		Expect(hub.Patch(ctx, ns, client.RawPatch("application/merge-patch+json",
			[]byte(`{"metadata":{"labels":{"`+tenancy.LabelRetired+`":"`+tenancy.NameCleared+`"}}}`)))).Should(Succeed())
		Eventually(func() error { return as("top@e2e").Create(ctx, tenant(name, parent, "new@e2e")) }, 20*time.Second).Should(Succeed())
		ready(name)
		Eventually(func() error { return reads("new@e2e") }, time.Minute).Should(Succeed())
		Expect(hub.Get(ctx, home, ns)).Should(Succeed())
		Expect(ns.Labels).ShouldNot(HaveKey(tenancy.LabelRetired))
	})
})
