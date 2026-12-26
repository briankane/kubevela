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
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"helm.sh/helm/v3/pkg/chartutil"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"
)

const templateVersionsPolicy = "vela-core/templates/template-versions-policy.yaml"

var _ = Describe("The chart's settings for Application templates", func() {
	served := append(chartutil.VersionSet{admissionPolicyAPI}, chartutil.DefaultVersionSet...)

	It("is there unless declined, with the values of an older release too", func() {
		for _, values := range []map[string]interface{}{nil, {"applicationTemplates": nil},
			{"applicationTemplates": map[string]interface{}{"protectVersions": nil}}} {
			rendered, err := renderFor(values, served)
			Expect(err).NotTo(HaveOccurred())
			Expect(rendered[templateVersionsPolicy]).To(ContainSubstring("kind: ValidatingAdmissionPolicyBinding"))
		}
		rendered, err := renderFor(map[string]interface{}{"applicationTemplates": map[string]interface{}{"protectVersions": false}}, served)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(rendered[templateVersionsPolicy])).To(BeEmpty())
	})

	It("comes with a setting that turns templates on", func() {
		for enabled, values := range map[string]map[string]interface{}{
			"false": {"applicationTemplates": nil},
			"true":  {"applicationTemplates": map[string]interface{}{"enabled": true}},
		} {
			rendered, err := renderFor(values, served)
			Expect(err).NotTo(HaveOccurred())
			Expect(rendered["vela-core/templates/kubevela-controller.yaml"]).To(ContainSubstring("--feature-gates=EnableApplicationTemplates=" + enabled + `"`))
		}
	})

	It("is left out on a cluster that serves no such policies", func() {
		var without chartutil.VersionSet
		for _, version := range chartutil.DefaultVersionSet {
			if version != admissionPolicyAPI {
				without = append(without, version)
			}
		}
		rendered, err := renderFor(nil, without)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.TrimSpace(rendered[templateVersionsPolicy])).To(BeEmpty())
	})

	It("lets only vela-core publish a version, on an API server", func() {
		const namespace, refusal = "vela-system", "vela template publish"
		ctx := context.Background()
		// The group gets each user past RBAC, so that only the policy decides.
		as := func(username string) client.Client {
			cfg := rest.CopyConfig(testConfig)
			cfg.Impersonate = rest.ImpersonationConfig{UserName: username, Groups: []string{"system:masters"}}
			c, err := client.New(cfg, client.Options{})
			Expect(err).NotTo(HaveOccurred())
			return c
		}
		admin, velaCore, mallory := as("admin"), as("system:serviceaccount:vela-system:kubevela-vela-core"), as("mallory")
		revision := func() *unstructured.Unstructured {
			return &unstructured.Unstructured{Object: map[string]interface{}{
				"apiVersion": "core.oam.dev/v1alpha1", "kind": "ApplicationTemplateRevision",
				"metadata": map[string]interface{}{"name": "redis-v1.2.0", "namespace": namespace,
					"labels": map[string]interface{}{"template.oam.dev/name": "redis"}},
				"spec": map[string]interface{}{"version": "1.2.0", "hash": "a",
					"template": map[string]interface{}{"files": map[string]interface{}{"template.cue": "output: components: []"}}},
			}}
		}
		Expect(client.IgnoreAlreadyExists(admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: namespace}}))).To(Succeed())
		rendered, err := renderFor(nil, served)
		Expect(err).NotTo(HaveOccurred())
		for _, doc := range strings.Split(rendered[templateVersionsPolicy], "\n---\n") {
			obj := &unstructured.Unstructured{}
			Expect(yaml.Unmarshal([]byte(doc), &obj.Object)).To(Succeed())
			Expect(admin.Create(ctx, obj)).To(Succeed())
			DeferCleanup(func() { Expect(client.IgnoreNotFound(admin.Delete(ctx, obj))).To(Succeed()) })
		}
		// The policy takes effect once the API server has loaded it.
		Eventually(func(g Gomega) {
			g.Expect(mallory.Create(ctx, revision(), client.DryRunAll)).To(MatchError(ContainSubstring(refusal)))
		}).WithTimeout(30 * time.Second).Should(Succeed())

		Expect(velaCore.Create(ctx, revision())).To(Succeed())
		patch := func(c client.Client, body string) error {
			return c.Patch(ctx, revision(), client.RawPatch("application/merge-patch+json", []byte(body)))
		}
		By("keeping the template it is a version of")
		Expect(patch(mallory, `{"metadata":{"labels":{"template.oam.dev/name":"mysql"}}}`)).To(MatchError(ContainSubstring(refusal)))
		Expect(patch(mallory, `{"metadata":{"labels":null}}`)).To(MatchError(ContainSubstring(refusal)))
		By("leaving other metadata, and deletes, to RBAC and the webhook")
		Expect(patch(mallory, `{"metadata":{"labels":{"team":"data"},"annotations":{"a":"b"}}}`)).To(Succeed())
		Expect(mallory.Delete(ctx, revision())).To(Succeed())
	})
})
