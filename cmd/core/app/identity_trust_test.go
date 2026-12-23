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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/chartutil"
	"helm.sh/helm/v3/pkg/engine"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	"sigs.k8s.io/yaml"

	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/cmd/core/app/config"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// render renders the vela-core chart with values, as a tool without access to the cluster
// renders it, and returns the manifests by template name.
func render(values map[string]interface{}) (map[string]string, error) {
	return renderFor(values, chartutil.DefaultCapabilities.APIVersions)
}

// renderFor is render for a cluster that serves apiVersions.
func renderFor(values map[string]interface{}, apiVersions chartutil.VersionSet) (map[string]string, error) {
	chart, err := loader.Load("../../../charts/vela-core")
	Expect(err).NotTo(HaveOccurred())
	capabilities := *chartutil.DefaultCapabilities
	capabilities.APIVersions = apiVersions
	vals, err := chartutil.ToRenderValues(chart, values,
		chartutil.ReleaseOptions{Name: "kubevela", Namespace: "vela-system", IsInstall: true}, &capabilities)
	Expect(err).NotTo(HaveOccurred())
	return engine.Render(chart, vals)
}

// renderChart renders the vela-core chart with values.
func renderChart(values map[string]interface{}) error {
	_, err := render(values)
	return err
}

// applicationWebhookPolicies renders the vela-core chart with values and returns the failure
// policy of each mutating webhook.
func applicationWebhookPolicies(values map[string]interface{}) (map[string]string, error) {
	rendered, err := render(values)
	if err != nil {
		return nil, err
	}
	configuration := &admissionregistrationv1.MutatingWebhookConfiguration{}
	Expect(yaml.Unmarshal([]byte(rendered["vela-core/templates/admission-webhooks/mutatingWebhookConfiguration.yaml"]), configuration)).To(Succeed())
	policies := map[string]string{}
	for _, hook := range configuration.Webhooks {
		Expect(hook.FailurePolicy).NotTo(BeNil(), hook.Name)
		policies[hook.Name] = string(*hook.FailurePolicy)
	}
	return policies, nil
}

var _ = Describe("Authentication needs the webhook that stamps identities", func() {
	// webhook is the webhook configuration of a controller the chart deploys with
	// authentication on.
	webhook := func(change func(*config.WebhookConfig)) *config.WebhookConfig {
		c := &config.WebhookConfig{UseWebhook: true, ConfigurationName: "kubevela-vela-core-admission", FailurePolicy: "Fail"}
		if change != nil {
			change(c)
		}
		return c
	}

	DescribeTable("at controller start",
		func(authenticate, workerShard bool, change func(*config.WebhookConfig), refusal string) {
			err := checkAuthentication(authenticate, workerShard, webhook(change))
			if refusal == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(refusal)))
			Expect(err).To(MatchError(ContainSubstring("AuthenticateApplication")))
		},
		Entry("authentication on, as the chart deploys it", true, false, nil, ""),
		Entry("authentication on, webhook off", true, false, func(c *config.WebhookConfig) { c.UseWebhook = false }, "--use-webhook"),
		Entry("authentication on, webhook off, in a worker shard, which serves no webhook", true, true,
			func(c *config.WebhookConfig) { c.UseWebhook = false }, ""),
		Entry("authentication on, in a worker shard", true, true, nil, ""),
		Entry("authentication on, no name of the webhook registration (cert-manager)", true, false,
			func(c *config.WebhookConfig) { c.ConfigurationName, c.FailurePolicy = "", "" }, ""),
		Entry("authentication on, the webhook letting Applications in when it cannot be reached", true, false,
			func(c *config.WebhookConfig) { c.FailurePolicy = "Ignore" }, "--webhook-failure-policy=Ignore"),
		Entry("authentication on, failure policy Ignore, in a worker shard, which sets no failure policy", true, true,
			func(c *config.WebhookConfig) { c.UseWebhook, c.FailurePolicy = false, "Ignore" }, ""),
		Entry("authentication on, no failure policy for vela-core to set", true, false,
			func(c *config.WebhookConfig) { c.FailurePolicy = "" }, ""),
		Entry("authentication off, webhook off", false, false,
			func(c *config.WebhookConfig) { c.UseWebhook, c.ConfigurationName, c.FailurePolicy = false, "", "" }, ""),
		Entry("authentication off, the webhook letting requests in when it cannot be reached", false, false,
			func(c *config.WebhookConfig) { c.FailurePolicy = "Ignore" }, ""),
	)

	Describe("at controller start, with a group pattern groups cannot be matched against", func() {
		BeforeEach(func() {
			pattern := auth.AuthenticationGroupPattern
			auth.AuthenticationGroupPattern = "kubevela:("
			DeferCleanup(func() { auth.AuthenticationGroupPattern = pattern })
		})

		It("refuses authentication", func() {
			Expect(checkAuthentication(true, false, webhook(nil))).To(MatchError(ContainSubstring("--authentication-group-pattern")))
		})

		It("starts without authentication, which does not read the pattern", func() {
			Expect(checkAuthentication(false, false, webhook(nil))).To(Succeed())
		})
	})

	It("and approvals that count", func() {
		DeferCleanup(func(account string, was int32) {
			oamoperation.DefaultServiceAccount, oamoperation.Approvals = account, was
		},
			oamoperation.DefaultServiceAccount, oamoperation.Approvals)
		oamoperation.DefaultServiceAccount, oamoperation.Approvals = "vela-operations", -1
		Expect(checkOperations(true, false, &config.WebhookConfig{UseWebhook: true, FailurePolicy: "Fail"})).
			To(MatchError(ContainSubstring("--operation-approvals must be >= 0")))
	})

	It("and a depth that does", func() {
		DeferCleanup(func(account string, was int) { oamoperation.DefaultServiceAccount, oamoperation.MaxDepth = account, was },
			oamoperation.DefaultServiceAccount, oamoperation.MaxDepth)
		oamoperation.DefaultServiceAccount, oamoperation.MaxDepth = "vela-operations", -1
		Expect(checkOperations(true, false, &config.WebhookConfig{UseWebhook: true, FailurePolicy: "Fail"})).
			To(MatchError(ContainSubstring("--operation-max-depth must be >= 0")))
	})

	Describe("in the chart", func() {
		It("refuses authentication without admission webhooks", func() {
			err := renderChart(map[string]interface{}{
				"authentication":    map[string]interface{}{"enabled": true},
				"admissionWebhooks": map[string]interface{}{"enabled": false},
			})
			Expect(err).To(MatchError(ContainSubstring("authentication.enabled needs admissionWebhooks.enabled")))
		})

		It("renders authentication with admission webhooks", func() {
			Expect(renderChart(map[string]interface{}{"authentication": map[string]interface{}{"enabled": true}})).To(Succeed())
		})

		DescribeTable("renders the webhook for Applications with failure policy Fail from the start",
			func(admissionWebhooks map[string]interface{}) {
				policies, err := applicationWebhookPolicies(map[string]interface{}{
					"authentication":    map[string]interface{}{"enabled": true},
					"admissionWebhooks": admissionWebhooks,
				})
				Expect(err).NotTo(HaveOccurred())
				Expect(policies).To(HaveKeyWithValue("mutating.core.oam.dev.v1beta1.applications", "Fail"))
			},
			Entry("with the serving cert vela-core makes, rendered without the cluster as GitOps tools render it", map[string]interface{}{}),
			Entry("with a serving cert from cert-manager", map[string]interface{}{"certManager": map[string]interface{}{"enabled": true}}),
			Entry("with a serving cert the operator supplies", map[string]interface{}{"patch": map[string]interface{}{"enabled": false}}),
		)

		It("leaves the other webhooks, and the webhook for Applications without authentication, as they were", func() {
			policies, err := applicationWebhookPolicies(map[string]interface{}{"authentication": map[string]interface{}{"enabled": true}})
			Expect(err).NotTo(HaveOccurred())
			Expect(policies).To(HaveKeyWithValue("mutating.core.oam-dev.v1beta1.componentdefinitions", "Ignore"),
				"vela-core sets it once its webhook server serves")

			policies, err = applicationWebhookPolicies(nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(policies).To(HaveKeyWithValue("mutating.core.oam.dev.v1beta1.applications", "Ignore"))
		})

		It("refuses authentication with a failure policy that lets Applications in when the webhook cannot be reached", func() {
			err := renderChart(map[string]interface{}{
				"authentication":    map[string]interface{}{"enabled": true},
				"admissionWebhooks": map[string]interface{}{"failurePolicy": "Ignore"},
			})
			Expect(err).To(MatchError(ContainSubstring("authentication.enabled does not go with admissionWebhooks.failurePolicy=Ignore")))
		})

		It("refuses Tenants with authentication, which leaves vela-core no right to write what they need", func() {
			on := map[string]interface{}{"enabled": true}
			Expect(renderChart(map[string]interface{}{"authentication": on, "tenancy": on})).To(MatchError(ContainSubstring("tenancy.enabled does not go with authentication.enabled yet")))
			Expect(renderChart(map[string]interface{}{"tenancy": on})).To(Succeed())
		})

		It("renders that failure policy while authentication is off", func() {
			Expect(renderChart(map[string]interface{}{"admissionWebhooks": map[string]interface{}{"failurePolicy": "Ignore"}})).To(Succeed())
		})

		It("renders without admission webhooks while authentication is off", func() {
			Expect(renderChart(map[string]interface{}{"admissionWebhooks": map[string]interface{}{"enabled": false}})).To(Succeed())
		})
	})
})

var _ = Describe("Operations need the webhook that checks them", func() {
	DescribeTable("at controller start",
		func(enabled, workerShard, useWebhook bool, policy, refusal string) {
			DeferCleanup(func(was string) { oamoperation.DefaultServiceAccount = was }, oamoperation.DefaultServiceAccount)
			oamoperation.DefaultServiceAccount = "vela-operations"
			err := checkOperations(enabled, workerShard, &config.WebhookConfig{UseWebhook: useWebhook, FailurePolicy: policy})
			if refusal == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(refusal)))
			Expect(err).To(MatchError(ContainSubstring("EnableOperations")))
		},
		Entry("operations on, as the chart deploys it", true, false, true, "Fail", ""),
		Entry("operations on, webhook off", true, false, false, "Fail", "--use-webhook"),
		Entry("operations on, the webhook letting them in when it cannot be reached", true, false, true, "Ignore", "--webhook-failure-policy=Ignore"),
		Entry("operations on, webhook off, in a worker shard, which serves none", true, true, false, "Ignore", ""),
		Entry("operations off, webhook off", false, false, false, "Ignore", ""),
	)

	DescribeTable("and somebody for their steps to run as",
		func(account string, authenticate, asInvoker bool, refusal string) {
			DeferCleanup(func(was string) { oamoperation.DefaultServiceAccount = was }, oamoperation.DefaultServiceAccount)
			oamoperation.DefaultServiceAccount = account
			gates := func(a, i bool) {
				Expect(utilfeature.DefaultMutableFeatureGate.SetFromMap(map[string]bool{
					string(features.AuthenticateOperation): a, string(features.OperationsRunAsInvoker): i})).To(Succeed())
			}
			DeferCleanup(gates, false, false)
			gates(authenticate, asInvoker)
			err := checkOperations(true, false, &config.WebhookConfig{UseWebhook: true, FailurePolicy: "Fail"})
			if refusal == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(refusal)))
		},
		Entry("a default account", "vela-operations", false, false, ""),
		Entry("none", "", false, false, "--default-operation-service-account"),
		Entry("none, where such a template is refused at admission", "", true, false, ""),
		Entry("the invoker, with authentication off", "vela-operations", false, true, "needs AuthenticateOperation"),
		Entry("the invoker", "", true, true, ""),
	)

	Describe("in the chart", func() {
		on := map[string]interface{}{"enabled": true}
		It("refuses operations without admission webhooks, or with ones that let requests in", func() {
			Expect(renderChart(map[string]interface{}{"operations": on, "admissionWebhooks": map[string]interface{}{"enabled": false}})).
				To(MatchError(ContainSubstring("operations.enabled needs admissionWebhooks.enabled")))
			Expect(renderChart(map[string]interface{}{"operations": on, "admissionWebhooks": map[string]interface{}{"failurePolicy": "Ignore"}})).
				To(MatchError(ContainSubstring("operations.enabled does not go with admissionWebhooks.failurePolicy=Ignore")))
		})

		It("sends Operations and their templates to the webhook with either operations or tenancy on, failing closed from the start", func() {
			for _, values := range []map[string]interface{}{{"operations": on}, {"tenancy": on}} {
				rendered, err := render(values)
				Expect(err).NotTo(HaveOccurred())
				validating := &admissionregistrationv1.ValidatingWebhookConfiguration{}
				Expect(yaml.Unmarshal([]byte(rendered["vela-core/templates/admission-webhooks/validatingWebhookConfiguration.yaml"]), validating)).To(Succeed())
				policies := map[string]string{}
				for _, hook := range validating.Webhooks {
					policies[hook.Name] = string(*hook.FailurePolicy)
				}
				Expect(policies).To(HaveKeyWithValue("validating.core.oam.dev.v2alpha1.operations", "Fail"))
				Expect(policies).To(HaveKeyWithValue("validating.core.oam.dev.v2alpha1.operationtemplates", "Fail"))
				policies, err = applicationWebhookPolicies(values)
				Expect(err).NotTo(HaveOccurred())
				Expect(policies).To(HaveKeyWithValue("mutating.core.oam.dev.v2alpha1.operations", "Fail"))
				Expect(policies).To(HaveKeyWithValue("mutating.core.oam.dev.v2alpha1.operationtemplates", "Fail"))
			}
			policies, err := applicationWebhookPolicies(nil)
			Expect(err).NotTo(HaveOccurred())
			Expect(policies).NotTo(HaveKey("mutating.core.oam.dev.v2alpha1.operations"))
		})
	})
})
