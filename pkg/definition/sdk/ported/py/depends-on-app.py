"""depends-on-app, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (If, at, call, context, decl, eq, first_of, local, only_if, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import application, config_map
from vela_definitions.stdlib import yaml
from vela_definitions.k8s import ConfigMapRef
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, KubeApply, KubeApplyParams, KubeRead, KubeReadParams, KubeReadParamsOf

p = param_refs()
ctx = context()
apply = KubeApply.result("apply")
configMap = KubeRead.of(ConfigMapRef).result("configMap")
dependsOn = KubeRead.result("dependsOn")
template = local("template")

print(define_workflow_step(
	"depends-on-app",
	imports=["vela/builtin", "vela/kube"],
	description="Wait for the specified Application to complete.",
	params=decl({
		"name": string().describe("Specify the name of the dependent Application"),
		"namespace": string().describe("Specify the namespace of the dependent Application"),
	}),
	category="Application Delivery",
	idempotent=True,
	run={
		"dependsOn": call(KubeRead, KubeReadParams(
			value=application({
				"metadata": {
					"name": p.name,
					"namespace": p.namespace,
				},
			}),
		)),
		# An Application has no status.status until it is first reconciled, and the step waits for it.
		"load": {
			If(dependsOn.returns().err.is_set()): {
				"configMap": call(KubeRead.of(ConfigMapRef), KubeReadParamsOf(
					value=config_map({
						"metadata": {
							"name": p.name,
							"namespace": p.namespace,
						},
					}),
				)),
				"template": at(configMap.returns().value.data, "application"),
				"apply": call(KubeApply, KubeApplyParams(
					value=yaml.unmarshal(template),
				)),
				"wait": call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
					continue_=first_of(only_if(apply.returns().value.get("status", "status").is_set(), eq(apply.returns().value.get("status", "status"), "running")), False),
				)),
			},
			If(dependsOn.returns().err.is_unset()): {
				"wait": call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
					continue_=first_of(only_if(dependsOn.returns().value.get("status", "status").is_set(), eq(dependsOn.returns().value.get("status", "status"), "running")), False),
				)),
			},
		},
	},
))
