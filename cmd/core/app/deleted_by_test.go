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

package app

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"helm.sh/helm/v3/pkg/chartutil"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/rest"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/yaml"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/deletedby"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/deletion"
)

const (
	deletedByPolicy  = "vela-core/templates/deleted-by-policy.yaml"
	validatingConfig = "vela-core/templates/admission-webhooks/validatingWebhookConfiguration.yaml"
	deletionsWebhook = "validating.core.oam.dev.v1beta1.deletions"
)

var _ = Describe("Who deletes something", Ordered, func() {
	const namespace, refusal = "vela-system", "only KubeVela writes"
	ctx := context.Background()
	served := append(chartutil.VersionSet{admissionPolicyAPI}, chartutil.DefaultVersionSet...)
	on := map[string]interface{}{"operations": map[string]interface{}{"enabled": true}}
	var admin, velaCore, ann, bob client.Client
	var hooks *admissionregistrationv1.ValidatingWebhookConfiguration

	as := func(username string, extra map[string][]string) client.Client {
		cfg := rest.CopyConfig(testConfig)
		cfg.Impersonate = rest.ImpersonationConfig{UserName: username, Groups: []string{"system:masters"}, Extra: extra}
		c, err := client.New(cfg, client.Options{})
		Expect(err).NotTo(HaveOccurred())
		return c
	}
	object := func(version, kind, name string) *unstructured.Unstructured {
		u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/" + version, "kind": kind, "spec": map[string]interface{}{}}}
		u.SetName(name)
		if kind != "Tenant" {
			u.SetNamespace(namespace)
		}
		u.SetFinalizers([]string{"test.oam.dev/hold"})
		return u
	}
	app := func(name string) *unstructured.Unstructured {
		u := object("v1beta1", "Application", name)
		u.Object["spec"] = map[string]interface{}{"components": []interface{}{}}
		return u
	}
	made := func(u *unstructured.Unstructured) *unstructured.Unstructured {
		GinkgoHelper()
		Expect(admin.Create(ctx, u)).To(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(admin.Patch(ctx, u.DeepCopy(), client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"finalizers":null}}`))))).To(Succeed())
			Expect(client.IgnoreNotFound(admin.Delete(ctx, u))).To(Succeed())
		})
		return u
	}
	now := func(u *unstructured.Unstructured) *unstructured.Unstructured {
		GinkgoHelper()
		Expect(admin.Get(ctx, client.ObjectKeyFromObject(u), u)).To(Succeed())
		return u
	}
	by := func(u *unstructured.Unstructured) string {
		GinkgoHelper()
		r := deletedby.Of(now(u))
		if r == nil {
			return ""
		}
		return r.Username()
	}
	annotate := func(c client.Client, u *unstructured.Unstructured, value string) error {
		return c.Patch(ctx, u.DeepCopy(), client.RawPatch(types.MergePatchType, []byte(fmt.Sprintf(`{"metadata":{"annotations":{%q:%s}}}`, oam.AnnotationDeletedBy, value))))
	}

	BeforeAll(func() {
		gates, was := utilfeature.DefaultMutableFeatureGate, utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations)
		Expect(gates.SetFromMap(map[string]bool{string(features.EnableOperations): true})).To(Succeed())
		DeferCleanup(func() {
			Expect(gates.SetFromMap(map[string]bool{string(features.EnableOperations): was})).To(Succeed())
		})
		const role = "system:serviceaccount:access:vela-role-breakglass"
		_, name, ok := sessions.RoleOf(role)
		Expect(ok).To(BeTrue())
		session := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "access", Name: "s", Annotations: map[string]string{sessions.AnnotationUser: "ann"}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: name}, Status: accessv1alpha1.AccessSessionStatus{CredentialID: "JTI=1"}}

		admin, velaCore, ann, bob = as("admin", nil), as("system:serviceaccount:vela-system:kubevela-vela-core", nil), as("ann", nil), as("bob", nil)
		Expect(client.IgnoreAlreadyExists(admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}}))).To(Succeed())
		rendered, err := renderFor(on, served)
		Expect(err).NotTo(HaveOccurred())
		for _, doc := range strings.Split(rendered[deletedByPolicy], "\n---\n") {
			obj := &unstructured.Unstructured{}
			Expect(yaml.Unmarshal([]byte(doc), &obj.Object)).To(Succeed())
			Expect(admin.Create(ctx, obj)).To(Succeed())
			DeferCleanup(func() { Expect(client.IgnoreNotFound(admin.Delete(ctx, obj))).To(Succeed()) })
		}

		all := &admissionregistrationv1.ValidatingWebhookConfiguration{}
		Expect(yaml.Unmarshal([]byte(rendered[validatingConfig]), all)).To(Succeed())
		hooks = &admissionregistrationv1.ValidatingWebhookConfiguration{ObjectMeta: metav1.ObjectMeta{Name: "deletions"}}
		for _, h := range all.Webhooks {
			if h.Name == deletionsWebhook {
				Expect(*h.FailurePolicy).To(Equal(admissionregistrationv1.Ignore))
				hooks.Webhooks = append(hooks.Webhooks, h)
			}
		}
		Expect(hooks.Webhooks).To(HaveLen(1))
		install := envtest.WebhookInstallOptions{ValidatingWebhooks: []*admissionregistrationv1.ValidatingWebhookConfiguration{hooks}}
		Expect(install.Install(testConfig)).To(Succeed())
		DeferCleanup(func() { Expect(install.Cleanup()).To(Succeed()) })
		DeferCleanup(func() { Expect(client.IgnoreNotFound(admin.Delete(ctx, hooks))).To(Succeed()) })

		server := webhook.NewServer(webhook.Options{Host: install.LocalServingHost, Port: install.LocalServingPort, CertDir: filepath.Clean(install.LocalServingCertDir)})
		server.Register(deletion.ValidatingPath, &webhook.Admission{Handler: deletion.Recorder{Client: velaCore,
			Live: fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(session).Build()}})
		serving, stop := context.WithCancel(ctx)
		DeferCleanup(stop)
		go func() {
			defer GinkgoRecover()
			Expect(server.Start(serving)).To(Succeed())
		}()
		Eventually(func() error {
			conn, err := tls.Dial("tcp", net.JoinHostPort(install.LocalServingHost, fmt.Sprint(install.LocalServingPort)), &tls.Config{InsecureSkipVerify: true}) //nolint:gosec // a test's own server
			if err != nil {
				return err
			}
			return conn.Close()
		}).WithTimeout(20 * time.Second).Should(Succeed())

		// The webhook and the policy take effect once the API server has loaded them.
		probe, n := made(app("probe")), 0
		Eventually(func(g Gomega) {
			n++
			g.Expect(annotate(bob, probe, fmt.Sprintf(`"%d"`, n))).To(MatchError(ContainSubstring(refusal)))
		}).WithTimeout(30 * time.Second).Should(Succeed())
		Eventually(func(g Gomega) {
			n++
			u := made(app(fmt.Sprintf("probe-%d", n)))
			g.Expect(ann.Delete(ctx, u.DeepCopy())).To(Succeed())
			g.Expect(by(u)).To(Equal("ann"))
		}).WithTimeout(30 * time.Second).WithPolling(time.Second).Should(Succeed())
	})

	It("is asked for only where Operations are on", func() {
		rendered, err := renderFor(nil, served)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(rendered[deletedByPolicy])).To(BeEmpty())
		Expect(rendered[validatingConfig]).NotTo(ContainSubstring(deletionsWebhook))
	})

	It("is on record on each kind, and stays who did first", func() {
		tenant, project, cluster := object("v1alpha1", "Tenant", "acme"), object("v1alpha1", "Project", "api"), object("v1beta1", "SpokeCluster", "edge")
		cluster.Object["spec"] = map[string]interface{}{"credential": map[string]interface{}{"type": "kubeconfig", "kubeconfig": map[string]interface{}{"secretRef": map[string]interface{}{"name": "edge"}}}}
		for _, u := range []*unstructured.Unstructured{app("plain"), tenant, project, cluster} {
			made(u)
			Expect(ann.Delete(ctx, u.DeepCopy())).To(Succeed(), u.GetKind())
			Expect(by(u)).To(Equal("ann"), u.GetKind())
			Expect(bob.Delete(ctx, u.DeepCopy())).To(Succeed(), u.GetKind())
			Expect(by(u)).To(Equal("ann"), u.GetKind())
		}
	})

	It("is not on record for a dry run", func() {
		u := made(app("dry"))
		Expect(ann.Delete(ctx, u.DeepCopy(), client.DryRunAll)).To(Succeed())
		Expect(now(u).GetAnnotations()).NotTo(HaveKey(oam.AnnotationDeletedBy))
	})

	It("is on record for a delete of one version, which has to be read again once", func() {
		u := made(app("version"))
		exactly := func() client.Preconditions {
			return client.Preconditions{UID: ptr.To(u.GetUID()), ResourceVersion: ptr.To(u.GetResourceVersion())}
		}
		Expect(apierrors.IsConflict(ann.Delete(ctx, u.DeepCopy(), exactly()))).To(BeTrue())
		now(u)
		Expect(ann.Delete(ctx, u.DeepCopy(), exactly())).To(Succeed())
		Expect(by(u)).To(Equal("ann"))
	})

	It("is not taken from what the object already said", func() {
		By("one written as it is created")
		u := app("forged")
		u.SetAnnotations(map[string]string{oam.AnnotationDeletedBy: fmt.Sprintf(`{"user":"ann","uid":"","at":%q}`, time.Now().Format(time.RFC3339))})
		made(u)
		Expect(bob.Delete(ctx, u.DeepCopy())).To(Succeed())
		Expect(by(u)).To(Equal("bob"))
		By("one of a delete that did not go through")
		u = made(app("stale"))
		Expect(annotate(velaCore, u, fmt.Sprintf("%q", fmt.Sprintf(`{"user":"ann","uid":%q,"at":"2026-01-01T00:00:00Z"}`, u.GetUID())))).To(Succeed())
		Expect(bob.Delete(ctx, u.DeepCopy())).To(Succeed())
		Expect(by(u)).To(Equal("bob"))
	})

	It("is whoever is behind a role, and whoever deletes it again where nobody can be named", func() {
		const role = "system:serviceaccount:access:vela-role-breakglass"
		u := made(app("role"))
		Expect(as(role, map[string][]string{"authentication.kubernetes.io/credential-id": {"JTI=1"}}).Delete(ctx, u.DeepCopy())).To(Succeed())
		Expect(by(u)).To(Equal("ann"))
		Expect(deletedby.Of(u).User).To(Equal(role))

		u = made(app("unnamed"))
		Expect(as(role, nil).Delete(ctx, u.DeepCopy())).To(Succeed())
		Expect(deletedby.Of(now(u)).User).To(Equal(role))
		Expect(by(u)).To(BeEmpty())
		Expect(bob.Delete(ctx, u.DeepCopy())).To(Succeed())
		Expect(by(u)).To(Equal("bob"))
	})

	It("is whoever KubeVela says it deletes it for", func() {
		for name, r := range map[string]*deletedby.Record{"passed": {User: "ann"}, "passed-nobody": nil} {
			u := made(app(name))
			Expect(deletedby.PassOn(u, r)).To(Succeed())
			Expect(velaCore.Update(ctx, u)).To(Succeed())
			Expect(velaCore.Delete(ctx, u.DeepCopy())).To(Succeed())
			if r != nil {
				Expect(by(u)).To(Equal("ann"))
				continue
			}
			Expect(deletedby.Of(now(u))).To(BeNil())
			Expect(bob.Delete(ctx, u.DeepCopy())).To(Succeed())
			Expect(by(u)).To(Equal("bob"))
		}
	})

	It("is KubeVela's alone to write", func() {
		u := made(app("held"))
		Expect(annotate(ann, u, `"x"`)).To(MatchError(ContainSubstring(refusal)))
		Expect(annotate(velaCore, u, `"x"`)).To(Succeed())
		Expect(annotate(ann, u, `null`)).To(Succeed())
		Expect(ann.Delete(ctx, u.DeepCopy())).To(Succeed())
		Expect(annotate(ann, u, `null`)).To(MatchError(ContainSubstring(refusal)))
		Expect(annotate(ann, u, `"x"`)).To(MatchError(ContainSubstring(refusal)))
		Expect(ann.Patch(ctx, u.DeepCopy(), client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"labels":{"a":"b"}}}`)))).To(Succeed())
		Expect(by(u)).To(Equal("ann"))
	})

	// Last, since it takes the webhook away and brings it back.
	It("is whoever deletes it again where the webhook was not asked", func() {
		Expect(admin.Get(ctx, client.ObjectKeyFromObject(hooks), hooks)).To(Succeed())
		saved := hooks.DeepCopy()
		saved.ResourceVersion, saved.UID = "", ""
		Expect(admin.Delete(ctx, hooks)).To(Succeed())
		n := 0
		var u *unstructured.Unstructured
		Eventually(func(g Gomega) {
			n++
			u = made(app(fmt.Sprintf("missed-%d", n)))
			g.Expect(ann.Delete(ctx, u.DeepCopy())).To(Succeed())
			g.Expect(by(u)).To(BeEmpty())
		}).WithTimeout(30 * time.Second).WithPolling(time.Second).Should(Succeed())
		Expect(admin.Create(ctx, saved)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(bob.Delete(ctx, u.DeepCopy())).To(Succeed())
			g.Expect(by(u)).To(Equal("bob"))
		}).WithTimeout(30 * time.Second).WithPolling(time.Second).Should(Succeed())
	})
})
