"""export2config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"export2config",
	{
		"description": "Export data to specified Kubernetes ConfigMap in your workflow.",
		"category": "Resource Management",
		"params": decl({
			"configName": string().describe("Specify the name of the config map"),
			"namespace": string().describe("Specify the namespace of the config map").optional(),
			"data": cue_type("{}").describe("Specify the data of config map"),
			"cluster": raw_param("#ExportCluster \u0026 {description: \"Specify the cluster of the config map\"}"),
		}),
		"run": {
			"apply": cue(r'''kube.#Apply & {
	$params: {
		value: {
			apiVersion: "v1"
			kind:       "ConfigMap"
			metadata: {
				namespace: *context.namespace | string
				name:      params.configName.value
				if params.namespace.value != _|_ {
					namespace: params.namespace.value
				}
			}
			data: params.data.value
		}
		cluster: params.cluster.value
	}
}'''),
		},
	},
	imports=["vela/kube"],
	prelude=r'''#ExportCluster: definition.#Parameter & {type: string, default: ""}
''',
))
