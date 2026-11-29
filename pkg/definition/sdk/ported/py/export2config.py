"""export2config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (If, call, context, decl, def_, param_of, param_refs, parameter_schema, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import config_map
from vela_definitions.k8s import ConfigMapRef
from vela_definitions.providers import KubeApply, KubeApplyParamsOf

p = param_refs()
ctx = context()
exportCluster = def_("ExportCluster")

print(define_workflow_step(
	"export2config",
	imports=["vela/kube"],
	helpers={
		exportCluster: parameter_schema.with_({
			"type": string_type,
			"default": "",
		}),
	},
	description="Export data to specified Kubernetes ConfigMap in your workflow.",
	params=decl({
		"configName": string().describe("Specify the name of the config map"),
		"namespace": string().describe("Specify the namespace of the config map").optional(),
		"data": param_of({}).describe("Specify the data of config map"),
		"cluster": exportCluster.with_({
			"description": "Specify the cluster of the config map",
		}),
	}),
	category="Resource Management",
	run={
		"apply": call(KubeApply.of(ConfigMapRef), KubeApplyParamsOf(
			cluster=p.cluster,
			value=config_map({
				"metadata": {
					"namespace": string_type.default(ctx.namespace),
					"name": p.configName,
					If(p.namespace.is_set()): {
						"namespace": p.namespace,
					},
				},
				"data": p.data,
			}),
		)),
	},
))
