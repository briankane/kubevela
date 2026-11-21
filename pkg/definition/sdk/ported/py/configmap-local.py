"""configmap-local, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"source",
	"configmap-local",
	{
		"description": "Reads a ConfigMap's data from the Application's own namespace on the cluster being rendered for. Values are strings, as Kubernetes stores them.",
		"schema": {
			"data": cue(r'''{
	[string]: string
}'''),
		},
		"storage": {
			"storageTTL": "5m",
			"onStaleFailure": "use-stale",
		},
		"params": decl({
			"name": string().describe("Name of the ConfigMap, read from the Application's own namespace"),
		}),
		"run": {
			"_cm": all_of(cue("kube.#Get"), {
				"$params": {
					"cluster": ctx.cluster,
					"resource": {
						"apiVersion": "v1",
						"kind": "ConfigMap",
						"metadata": {
							"name": p.name,
							"namespace": ctx.namespace,
						},
					},
				},
			}),
			"output": {
				"data": cue("_cm.$returns.data"),
			},
		},
	},
	imports=["vela/kube"],
))
