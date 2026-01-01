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

package v2alpha1_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/yaml"
)

func object(t *testing.T, kind, name, spec string) *unstructured.Unstructured {
	t.Helper()
	body := map[string]interface{}{}
	require.NoError(t, yaml.Unmarshal([]byte(spec), &body))
	return &unstructured.Unstructured{Object: map[string]interface{}{
		"apiVersion": "core.oam.dev/v2alpha1", "kind": kind,
		"metadata": map[string]interface{}{"namespace": "default", "name": name}, "spec": body}}
}

func TestOperationCRDs(t *testing.T) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS not set")
	}
	crds := filepath.Join("..", "..", "..", "charts", "vela-core", "crds")
	env := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{ErrorIfPathMissing: true, Paths: []string{
		filepath.Join(crds, "core.oam.dev_operations.yaml"), filepath.Join(crds, "core.oam.dev_operationtemplates.yaml")}}}
	cfg, err := env.Start()
	require.NoError(t, err)
	t.Cleanup(func() { _ = env.Stop() })
	c, err := client.New(cfg, client.Options{Scheme: runtime.NewScheme()})
	require.NoError(t, err)
	ctx := context.Background()

	steps := "\nworkflow: {steps: [{name: a, type: suspend}]}"
	for name, tc := range map[string]struct{ kind, spec, refused string }{
		"component target":                      {"Operation", `{template: t, target: {kind: Component, application: shop, name: web}}`, ""},
		"application target":                    {"Operation", `{template: t, target: {kind: Application, name: shop}}`, ""},
		"no target":                             {"Operation", `{template: t}`, ""},
		"component without application":         {"Operation", `{template: t, target: {kind: Component, name: web}}`, "application is required"},
		"application with application":          {"Operation", `{template: t, target: {kind: Application, application: shop, name: shop}}`, "must be omitted"},
		"target cluster":                        {"Operation", `{template: t, target: {kind: Application, name: shop, cluster: eu}}`, "cluster is reserved"},
		"unknown onfailure":                     {"Operation", `{template: t, retention: {onFailure: Keep}}`, "Unsupported value"},
		"component template":                    {"OperationTemplate", "attach: {allowedComponentTypes: [webservice]}" + steps, ""},
		"application template":                  {"OperationTemplate", "attach: {scope: Application, selector: {matchLabels: {a: b}}, annotations: {c: d}, requiredComponentTypes: [x]}" + steps, ""},
		"component template selector":           {"OperationTemplate", "attach: {scope: Component, selector: {matchLabels: {a: b}}}" + steps, "apply to scope Application only"},
		"component template annotations":        {"OperationTemplate", "attach: {scope: Component, annotations: {a: b}}" + steps, "apply to scope Application only"},
		"application template with types":       {"OperationTemplate", "attach: {scope: Application, allowedComponentTypes: [x]}" + steps, "applies to scope Component only"},
		"none template with types":              {"OperationTemplate", "attach: {scope: None, allowedComponentTypes: [x]}" + steps, "applies to scope Component only"},
		"migration":                             {"OperationTemplate", "attach: {hook: {migrate: {from: aws/v1/bucket, to: gcp/v1/bucket, leftovers: Keep}}}" + steps, ""},
		"migration without leftovers":           {"OperationTemplate", "attach: {hook: {migrate: {from: aws/v1/bucket, to: gcp/v1/bucket}}}" + steps, "leftovers: Required value"},
		"migration to itself":                   {"OperationTemplate", "attach: {hook: {migrate: {from: a, to: a, leftovers: Keep}}}" + steps, "from and to are the same type"},
		"application migration":                 {"OperationTemplate", "attach: {scope: Application, hook: {migrate: {from: a, to: b, leftovers: Keep}}}" + steps, "hook.migrate applies to scope Component only"},
		"hook with no change":                   {"OperationTemplate", "attach: {hook: {timeout: 1h}}" + steps, "names one change"},
		"hook that goes on":                     {"OperationTemplate", "attach: {hook: {migrate: {from: a, to: b, leftovers: Keep}, timeout: 1h, onTimeout: Continue}}" + steps, ""},
		"hook with no time to run":              {"OperationTemplate", "attach: {hook: {migrate: {from: a, to: b, leftovers: Keep}, timeout: 0s}}" + steps, "must be longer than 0s"},
		"hook that says after no time":          {"OperationTemplate", "attach: {hook: {migrate: {from: a, to: b, leftovers: Keep}, onTimeout: Continue}}" + steps, "timeout, which is not given"},
		"hook with two changes":                 {"OperationTemplate", "attach: {hook: {migrate: {from: a, to: b, leftovers: Keep}, remove: {}}}" + steps, "names one change"},
		"tenant removal":                        {"OperationTemplate", "attach: {scope: Tenant, hook: {remove: {}, timeout: 1h}}" + steps, ""},
		"project removal":                       {"OperationTemplate", "attach: {scope: Project, hook: {remove: {}}}" + steps, ""},
		"tenant template that is no hook":       {"OperationTemplate", "attach: {scope: Tenant}" + steps, "give hook.remove or hook.upgrade"},
		"application removal":                   {"OperationTemplate", "attach: {scope: Application, hook: {remove: {}}}" + steps, ""},
		"component removal":                     {"OperationTemplate", "attach: {allowedComponentTypes: [postgres], hook: {remove: {}}}" + steps, ""},
		"component removal of any type":         {"OperationTemplate", "attach: {hook: {remove: {}}}" + steps, "hook.remove of scope Component needs allowedComponentTypes"},
		"removal of nothing it can be":          {"OperationTemplate", "attach: {scope: None, hook: {remove: {}}}" + steps, "hook.remove does not apply to scope None"},
		"addon removal":                         {"OperationTemplate", "attach: {scope: Addon, hook: {remove: {addon: kafka}}}" + steps, ""},
		"addon removal of no addon":             {"OperationTemplate", "attach: {scope: Addon, hook: {remove: {}}}" + steps, "hook.remove.addon goes with scope Addon"},
		"addon template that is no hook":        {"OperationTemplate", "attach: {scope: Addon}" + steps, "give hook.remove or hook.upgrade"},
		"addon upgrade":                         {"OperationTemplate", "attach: {scope: Addon, hook: {upgrade: {addon: kafka, from: '<2.0.0', to: '>=2.0.0'}}}" + steps, ""},
		"addon upgrade of no addon":             {"OperationTemplate", "attach: {scope: Addon, hook: {upgrade: {}}}" + steps, "hook.upgrade.addon goes with scope Addon"},
		"addon upgrade and removal":             {"OperationTemplate", "attach: {scope: Addon, hook: {upgrade: {addon: kafka}, remove: {addon: kafka}}}" + steps, "names one change"},
		"tenant upgrade":                        {"OperationTemplate", "attach: {scope: Tenant, hook: {upgrade: {blueprint: standard, namespace: platform, from: '<2.0.0'}}}" + steps, ""},
		"tenant upgrade of an addon":            {"OperationTemplate", "attach: {scope: Tenant, hook: {upgrade: {addon: kafka}}}" + steps, "hook.upgrade.blueprint goes with scope Tenant"},
		"cluster upgrade":                       {"OperationTemplate", "attach: {scope: Cluster, clusterSelector: {matchLabels: {region: eu}}, hook: {upgrade: {blueprint: standard, namespace: infra, to: '>=2.0.0'}}}" + steps, ""},
		"cluster upgrade of an addon":           {"OperationTemplate", "attach: {scope: Cluster, hook: {upgrade: {addon: kafka}}}" + steps, "hook.upgrade.blueprint goes with scope"},
		"upgrade of a cluster":                  {"Operation", `{template: t, target: {kind: Cluster, name: eu}, clusters: [eu], upgrade: {uid: u, namespace: infra, from: 1.0.0, to: 2.0.0, revision: standard-v1.0.0, clusters: [eu], cluster: {blueprint: standard, since: "2026-12-30T10:00:00Z"}}}`, ""},
		"addon upgrade of a blueprint":          {"OperationTemplate", "attach: {scope: Addon, hook: {upgrade: {addon: kafka, blueprint: standard}}}" + steps, "hook.upgrade.blueprint goes with scope Tenant"},
		"addon upgrade with a namespace":        {"OperationTemplate", "attach: {scope: Addon, hook: {upgrade: {addon: kafka, namespace: platform}}}" + steps, "hook.upgrade.namespace goes with scope Tenant"},
		"project upgrade":                       {"OperationTemplate", "attach: {scope: Project, hook: {upgrade: {blueprint: standard}}}" + steps, "hook.upgrade goes with scope Addon, Tenant or Cluster"},
		"tenant removal of an addon":            {"OperationTemplate", "attach: {scope: Tenant, hook: {remove: {addon: kafka}}}" + steps, "hook.remove.addon goes with scope Addon"},
		"addon target":                          {"Operation", `{template: t, target: {kind: Addon, name: kafka}, removal: {uid: u, namespace: vela-system, addon: {version: 1.0.0, clusters: [local]}}}`, ""},
		"removal of nothing":                    {"Operation", `{template: t, target: {kind: Addon, name: kafka}, removal: {uid: u, namespace: ns}}`, "it is of an addon, of an Application, of a component, of a cluster, or of a Tenant or a Project"},
		"removal of an addon in a tenant":       {"Operation", `{template: t, target: {kind: Addon, name: kafka}, removal: {uid: u, namespace: ns, tenantPath: [acme], addon: {}}}`, "it is of an addon, of an Application, of a component, of a cluster, or of a Tenant or a Project"},
		"application target of a removal":       {"Operation", `{template: t, target: {kind: Application, name: shop}, removal: {uid: u, namespace: ns, application: {components: [{name: db, type: postgres}], clusters: [local]}}}`, ""},
		"removal of an application in a tenant": {"Operation", `{template: t, target: {kind: Application, name: shop}, removal: {uid: u, namespace: ns, tenantPath: [acme], application: {}}}`, "it is of an addon, of an Application, of a component, of a cluster, or of a Tenant or a Project"},
		"component target of a removal":         {"Operation", `{template: t, target: {kind: Component, application: shop, name: db}, removal: {uid: u, namespace: ns, component: {type: postgres, revision: shop-v1, namespace: prod}}}`, ""},
		"component target of a removal, bare":   {"Operation", `{template: t, target: {kind: Component, application: shop, name: db}, removal: {uid: u, namespace: ns, component: {type: postgres}}}`, "revision"},
		"cluster template":                      {"OperationTemplate", "attach: {scope: Cluster, clusterSelector: {matchLabels: {env: prod}}}" + steps, ""},
		"cluster target":                        {"Operation", `{template: t, target: {kind: Cluster, name: eu}}`, ""},
		"cluster target in a cluster":           {"Operation", `{template: t, target: {kind: Cluster, name: eu, cluster: eu}}`, "cluster is reserved"},
		"cluster removal":                       {"OperationTemplate", "attach: {scope: Cluster, clusterSelector: {matchLabels: {env: prod}}, hook: {remove: {}}}" + steps, ""},
		"cluster target of a removal":           {"Operation", `{template: t, target: {kind: Cluster, name: eu}, clusters: [eu], removal: {uid: u, namespace: ns, cluster: {labels: {env: prod}, kubernetesVersion: v1.34.1, blueprint: {name: base, version: 1.2.0}, planeOutputs: {network: {vpc: vpc-1}, notes: {}}, applications: [{name: shop, namespace: team}], destroyed: true}}}`, ""},
		"removal of a cluster in a tenant":      {"Operation", `{template: t, target: {kind: Cluster, name: eu}, clusters: [eu], removal: {uid: u, namespace: ns, tenantPath: [acme], cluster: {}}}`, "of a cluster, or of a Tenant or a Project"},
		"tenant target":                         {"Operation", `{template: t, target: {kind: Tenant, name: acme}, removal: {uid: u, namespace: ns, tenantPath: [acme]}}`, ""},
		"project target":                        {"Operation", `{template: t, target: {kind: Project, tenant: acme, name: api}}`, ""},
		"project target of no tenant":           {"Operation", `{template: t, target: {kind: Project, name: api}}`, "tenant goes with kind Project"},
		"tenant target in a tenant":             {"Operation", `{template: t, target: {kind: Tenant, tenant: acme, name: api}}`, "tenant goes with kind Project"},
		"tenant target in an application":       {"Operation", `{template: t, target: {kind: Tenant, application: shop, name: api}}`, "application must be omitted"},
		"migration in some clusters":            {"OperationTemplate", "attach: {clusterSelector: {}, hook: {migrate: {from: a, to: b, leftovers: Keep}}}" + steps, "not with allowedComponentTypes or clusterSelector"},
		"openapi parameters":                    {"OperationTemplate", "attach: {scope: None}\nparameters: {openAPIV3: {type: object}}" + steps, "parameters.cue"},
		"approval":                              {"OperationTemplate", "attach: {scope: None}\napproval: {before: a, rules: [{when: x}]}" + steps, ""},
		"approval by nobody":                    {"OperationTemplate", "attach: {scope: None}\napproval: {count: 0}" + steps, "greater than or equal to 1"},
		"start delay":                           {"OperationTemplate", "attach: {scope: None}\nstartSuspended: false\nstartDelay: 30s" + steps, ""},
		"start delay of nothing":                {"OperationTemplate", "attach: {scope: None}\nstartDelay: 0s" + steps, "must be longer than 0s"},
		"start delay when suspended":            {"OperationTemplate", "attach: {scope: None}\nstartSuspended: true\nstartDelay: 30s" + steps, "startDelay does not go with it"},
		"unknown impact":                        {"OperationTemplate", "attach: {scope: None}\nworkflow: {steps: [{name: a, type: suspend, meta: {impact: High}}]}", "Unsupported value"},
	} {
		t.Run(name, func(t *testing.T) {
			err := c.Create(ctx, object(t, tc.kind, "x", tc.spec), client.DryRunAll)
			if tc.refused == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.refused)
		})
	}

	t.Run("a step keeps its impact, description and the workflow its mode", func(t *testing.T) {
		u := object(t, "OperationTemplate", "kept", "attach: {scope: None}\nworkflow: {mode: {steps: DAG}, steps: [{name: a, type: step-group, subSteps: [{name: b, type: suspend, meta: {impact: Irreversible, description: wipes}}]}]}")
		require.NoError(t, c.Create(ctx, u))
		mode, _, _ := unstructured.NestedString(u.Object, "spec", "workflow", "mode", "steps")
		require.Equal(t, "DAG", mode)
		got, _, _ := unstructured.NestedSlice(u.Object, "spec", "workflow", "steps")
		sub := got[0].(map[string]interface{})["subSteps"].([]interface{})[0].(map[string]interface{})
		require.Equal(t, map[string]interface{}{"impact": "Irreversible", "description": "wipes"}, sub["meta"])
	})

	op := object(t, "Operation", "once", `{template: t, target: {kind: Application, name: shop}, parameters: {days: 3, nested: {a: 1}}}`)
	require.NoError(t, c.Create(ctx, op))
	for name, path := range map[string][]string{
		"template": {"spec", "template"}, "target": {"spec", "target", "name"},
		"parameter": {"spec", "parameters", "days"}, "nested parameter": {"spec", "parameters", "nested", "a"},
		"new parameter": {"spec", "parameters", "extra"},
	} {
		t.Run("immutable "+name, func(t *testing.T) {
			edited := op.DeepCopy()
			require.NoError(t, unstructured.SetNestedField(edited.Object, "changed", path...))
			require.ErrorContains(t, c.Update(ctx, edited), "spec is immutable")
		})
	}
	for name, tc := range map[string]struct{ request, refused string }{
		"a restart from a step": {"{action: restart, step: a, force: true, by: ann, time: \"2026-01-01T00:00:00Z\"}", ""},
		"an unknown action":     {"{action: delete}", "Unsupported value"},
		"no action":             {"{step: a}", "Required value"},
	} {
		t.Run("a request for "+name, func(t *testing.T) {
			asked, request := op.DeepCopy(), map[string]interface{}{}
			require.NoError(t, yaml.Unmarshal([]byte(tc.request), &request))
			require.NoError(t, unstructured.SetNestedMap(asked.Object, request, "status", "request"))
			err := c.Status().Update(ctx, asked, client.DryRunAll)
			if tc.refused != "" {
				require.ErrorContains(t, err, tc.refused)
				return
			}
			require.NoError(t, err)
			kept, _, _ := unstructured.NestedMap(asked.Object, "status", "request")
			require.Equal(t, request, kept)
		})
	}

	labelled := op.DeepCopy()
	labelled.SetLabels(map[string]string{"a": "b"})
	require.NoError(t, c.Update(ctx, labelled), "metadata stays editable")
}
