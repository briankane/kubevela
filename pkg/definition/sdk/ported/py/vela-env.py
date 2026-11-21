"""vela-env, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"source",
	"vela-env",
	{
		"description": "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
		"schema": {
			"name": cue("string"),
			"namespace": cue("string"),
			"managed": cue("bool"),
			"labels": cue(r'''{
	[string]: string
}'''),
			"annotations": cue(r'''{
	[string]: string
}'''),
		},
		"storage": {
			"storageTTL": "5m",
			"onStaleFailure": "use-stale",
		},
		"params": decl({
		}),
		"run": {
			"_ns": all_of(cue("kube.#Get"), {
				"$params": {
					"resource": {
						"apiVersion": "v1",
						"kind": "Namespace",
						"metadata": {
							"name": ctx.namespace,
						},
					},
				},
			}),
			"_labels": cue("*_ns.$returns.metadata.labels | {}"),
			"output": {
				"name": cue("*_labels[\"namespace.oam.dev/env\"] | context.namespace"),
				"namespace": ctx.namespace,
				"managed": cue("[if _labels[\"namespace.oam.dev/env\"] != _|_ {true}, false][0]"),
				"labels": cue("_labels"),
				"annotations": cue("*_ns.$returns.metadata.annotations | {}"),
			},
		},
	},
	imports=["vela/kube"],
))
