"""export2config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, ne, not_, or_, param_of, param_refs, parameter_schema, raw_param,
                                     string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import config_map
from vela_definitions.providers import KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
exportCluster = def_("ExportCluster")

print(define_workflow_step(
	"export2config",
	imports=["vela/kube"],
	helpers={
		exportCluster: all_of(parameter_schema, {
			"type": string_type,
			"default": "",
		}),
	},
	description="Export data to specified Kubernetes ConfigMap in your workflow.",
	category="Resource Management",
	params=decl({
		"configName": string().describe("Specify the name of the config map"),
		"namespace": string().describe("Specify the namespace of the config map").optional(),
		"data": param_of({}).describe("Specify the data of config map"),
		"cluster": all_of(exportCluster, {
			"description": "Specify the cluster of the config map",
		}),
	}),
	run={
		"apply": call(KubeApply, KubeApplyParams(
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
			cluster=p.cluster,
		)),
	},
))
