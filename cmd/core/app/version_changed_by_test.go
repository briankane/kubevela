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
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"helm.sh/helm/v3/pkg/chartutil"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/yaml"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/versionchange"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

var _ = Describe("Who changes a version", Ordered, func() {
	const (
		namespace      = "vela-system"
		mutatingConfig = "vela-core/templates/admission-webhooks/mutatingWebhookConfiguration.yaml"
		changesWebhook = "mutating.core.oam.dev.v1beta1.versionchanges"
		role           = "system:serviceaccount:access:vela-role-breakglass"
	)
	ctx := context.Background()
	served := append(chartutil.VersionSet{admissionPolicyAPI}, chartutil.DefaultVersionSet...)
	var admin, velaCore, ann, bob client.Client
	var stop context.CancelFunc

	as := func(username string, extra map[string][]string) client.Client {
		cfg := rest.CopyConfig(testConfig)
		cfg.Impersonate = rest.ImpersonationConfig{UserName: username, Groups: []string{"system:masters"}, Extra: extra}
		c, err := client.New(cfg, client.Options{})
		Expect(err).NotTo(HaveOccurred())
		return c
	}
	object := func(version, kind, name string, spec map[string]interface{}, annotations map[string]string) *unstructured.Unstructured {
		u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "core.oam.dev/" + version, "kind": kind, "spec": spec}}
		u.SetName(name)
		if kind != "Tenant" {
			u.SetNamespace(namespace)
		}
		u.SetAnnotations(annotations)
		return u
	}
	tenant := func(name string, annotations map[string]string) *unstructured.Unstructured {
		return object("v1alpha1", "Tenant", name, map[string]interface{}{"blueprintRef": map[string]interface{}{"name": "std"}}, annotations)
	}
	cluster := func(name string) *unstructured.Unstructured {
		return object("v1beta1", "SpokeCluster", name, map[string]interface{}{"credential": map[string]interface{}{"type": "kubeconfig",
			"kubeconfig": map[string]interface{}{"secretRef": map[string]interface{}{"name": "edge"}}}}, nil)
	}
	made := func(c client.Client, u *unstructured.Unstructured) *unstructured.Unstructured {
		GinkgoHelper()
		Expect(c.Create(ctx, u)).To(Succeed())
		DeferCleanup(func() { Expect(client.IgnoreNotFound(admin.Delete(ctx, u))).To(Succeed()) })
		return u
	}
	patch := func(c client.Client, u *unstructured.Unstructured, with string) error {
		return c.Patch(ctx, u, client.RawPatch(types.MergePatchType, []byte(with)))
	}
	pin := func(revision string) string {
		return fmt.Sprintf(`{"spec":{"blueprintRef":{"name":"std","revision":%q}}}`, revision)
	}
	by := func(u *unstructured.Unstructured) string {
		GinkgoHelper()
		Expect(admin.Get(ctx, client.ObjectKeyFromObject(u), u)).To(Succeed())
		who := oamoperation.VersionChangedBy(u)
		if who == nil {
			return ""
		}
		Expect(who.Time).NotTo(BeNil())
		if who.Person != "" {
			return who.Person
		}
		return who.User
	}
	claim := map[string]string{oam.AnnotationVersionChangedBy: `{"user":"cat","time":"2026-01-01T00:00:00Z"}`}

	BeforeAll(func() {
		gates, was := utilfeature.DefaultMutableFeatureGate, utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations)
		Expect(gates.SetFromMap(map[string]bool{string(features.EnableOperations): true})).To(Succeed())
		DeferCleanup(func() {
			Expect(gates.SetFromMap(map[string]bool{string(features.EnableOperations): was})).To(Succeed())
		})
		_, name, ok := sessions.RoleOf(role)
		Expect(ok).To(BeTrue())
		session := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "access", Name: "s", Annotations: map[string]string{sessions.AnnotationUser: "ann"}},
			Spec: accessv1alpha1.AccessSessionSpec{Role: name}, Status: accessv1alpha1.AccessSessionStatus{CredentialID: "JTI=1"}}

		admin, velaCore, ann, bob = as("admin", nil), as("system:serviceaccount:vela-system:kubevela-vela-core", nil), as("ann", nil), as("bob", nil)
		Expect(client.IgnoreAlreadyExists(admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}}))).To(Succeed())
		rendered, err := renderFor(map[string]interface{}{"operations": map[string]interface{}{"enabled": true}}, served)
		Expect(err).NotTo(HaveOccurred())
		all := &admissionregistrationv1.MutatingWebhookConfiguration{}
		Expect(yaml.Unmarshal([]byte(rendered[mutatingConfig]), all)).To(Succeed())
		hooks := &admissionregistrationv1.MutatingWebhookConfiguration{ObjectMeta: metav1.ObjectMeta{Name: "versionchanges"}}
		for _, h := range all.Webhooks {
			if h.Name == changesWebhook {
				Expect(*h.FailurePolicy).To(Equal(admissionregistrationv1.Fail))
				hooks.Webhooks = append(hooks.Webhooks, h)
			}
		}
		Expect(hooks.Webhooks).To(HaveLen(1))
		install := envtest.WebhookInstallOptions{MutatingWebhooks: []*admissionregistrationv1.MutatingWebhookConfiguration{hooks}}
		Expect(install.Install(testConfig)).To(Succeed())
		DeferCleanup(func() { Expect(install.Cleanup()).To(Succeed()) })
		DeferCleanup(func() { Expect(client.IgnoreNotFound(admin.Delete(ctx, hooks))).To(Succeed()) })

		server := webhook.NewServer(webhook.Options{Host: install.LocalServingHost, Port: install.LocalServingPort, CertDir: filepath.Clean(install.LocalServingCertDir)})
		server.Register(versionchange.MutatingPath, &webhook.Admission{Handler: versionchange.Recorder{Self: &operation.Self{Client: velaCore},
			Live: fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(session).Build()}})
		var serving context.Context
		serving, stop = context.WithCancel(ctx)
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
		probe, n := made(admin, tenant("probe", nil)), 0
		Eventually(func(g Gomega) {
			n++
			g.Expect(patch(ann, probe, pin(fmt.Sprintf("std-v1.0.%d", n)))).To(Succeed())
			g.Expect(by(probe)).To(Equal("ann"))
		}).WithTimeout(30 * time.Second).WithPolling(500 * time.Millisecond).Should(Succeed())
	})

	It("is asked for only where Operations are on", func() {
		rendered, err := renderFor(nil, served)
		Expect(err).NotTo(HaveOccurred())
		Expect(rendered[mutatingConfig]).NotTo(ContainSubstring(changesWebhook))
	})

	It("is on record for a Tenant and a SpokeCluster, until somebody else changes it", func() {
		for _, u := range []*unstructured.Unstructured{tenant("acme", nil), cluster("edge")} {
			made(admin, u)
			Expect(by(u)).To(BeEmpty(), u.GetKind())
			Expect(patch(ann, u, pin("std-v2.0.0"))).To(Succeed())
			Expect(by(u)).To(Equal("ann"), u.GetKind())
			Expect(patch(bob, u, `{"metadata":{"labels":{"a":"b"}}}`)).To(Succeed())
			Expect(patch(bob, u, pin("std-v2.0.0"))).To(Succeed())
			Expect(by(u)).To(Equal("ann"), u.GetKind())
			Expect(patch(bob, u, `{"spec":{"blueprintRef":{"revision":null}}}`)).To(Succeed())
			Expect(by(u)).To(Equal("bob"), u.GetKind())
			Expect(patch(velaCore, u, pin("std-v3.0.0"))).To(Succeed())
			Expect(by(u)).To(BeEmpty(), u.GetKind())
		}
	})

	It("is whoever publishes a version of a TenantBlueprint", func() {
		version := func(v string) string {
			return fmt.Sprintf(`{"metadata":{"annotations":{%q:%q}}}`, v1alpha1.AnnotationBlueprintVersion, v)
		}
		u := made(ann, object("v1alpha1", "TenantBlueprint", "std", map[string]interface{}{"planes": []interface{}{map[string]interface{}{"name": "net",
			"ref": map[string]interface{}{"name": "net", "revision": "net-v1.0.0"}}}}, map[string]string{v1alpha1.AnnotationBlueprintVersion: "1.0.0"}))
		Expect(by(u)).To(Equal("ann"))
		Expect(patch(bob, u, `{"metadata":{"labels":{"a":"b"}}}`)).To(Succeed())
		Expect(by(u)).To(Equal("ann"))
		Expect(patch(bob, u, version("1.1.0"))).To(Succeed())
		Expect(by(u)).To(Equal("bob"))
	})

	It("is whoever is behind a role", func() {
		u := made(admin, tenant("role", nil))
		Expect(patch(as(role, map[string][]string{"authentication.kubernetes.io/credential-id": {"JTI=1"}}), u, pin("std-v2.0.0"))).To(Succeed())
		Expect(by(u)).To(Equal("ann"))
		Expect(patch(as(role, nil), u, pin("std-v3.0.0"))).To(Succeed())
		Expect(by(u)).To(Equal(role))
	})

	It("is nobody's own to say", func() {
		u := made(bob, tenant("claimed", claim))
		Expect(by(u)).To(BeEmpty())
		Expect(patch(ann, u, pin("std-v2.0.0"))).To(Succeed())
		raw, err := json.Marshal(map[string]interface{}{"metadata": map[string]interface{}{"annotations": claim}})
		Expect(err).NotTo(HaveOccurred())
		for _, with := range []string{string(raw), fmt.Sprintf(`{"metadata":{"annotations":{%q:null}}}`, oam.AnnotationVersionChangedBy)} {
			Expect(patch(ann, u, with)).To(Succeed())
			Expect(by(u)).To(Equal("ann"))
		}
	})

	// Last, since it stops the webhook.
	It("is all that waits for the webhook", func() {
		u := made(admin, tenant("down", nil))
		stop()
		Eventually(func() error { return patch(ann, u, pin(fmt.Sprintf("std-v2.0.%d", time.Now().Unix()))) }).WithTimeout(20 * time.Second).Should(HaveOccurred())
		Expect(patch(ann, u, `{"metadata":{"labels":{"a":"b"}}}`)).To(Succeed())
		Expect(patch(ann, u, `{"spec":{"displayName":"Down"}}`)).To(Succeed())
		made(ann, tenant("new", nil))
	})
})
