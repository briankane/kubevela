"""export-data, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"export-data",
	{
		"description": "Export data to clusters specified by topology.",
		"category": "Application Delivery",
		"scope": "Application",
		"params": decl({
			"name": string().describe("Specify the name of the export destination").optional(),
			"namespace": string().describe("Specify the namespace of the export destination").optional(),
			"kind": enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
			"data": cue_type("{}").describe("Specify the data to export"),
			"topology": string().describe("Specify the topology to export").optional(),
		}),
		"run": {
			"object": {
				"apiVersion": "v1",
				"kind": p.kind,
				"metadata": {
					"namespace": cue("*context.namespace | string"),
					"name": cue("*context.name | string"),
					If(p.name.is_set()): {
						"name": p.name,
					},
					If(p.namespace.is_set()): {
						"namespace": p.namespace,
					},
				},
				If(eq(p.kind, "ConfigMap")): {
					"data": p.data,
				},
				If(eq(p.kind, "Secret")): {
					"stringData": p.data,
				},
			},
			"getPlacements": all_of(cue("op.#GetPlacementsFromTopologyPolicies"), {
				"policies": cue("*[] | [...string]"),
				If(p.topology.is_set()): {
					"policies": [
						p.topology,
					],
				},
			}),
			"apply": cue(r'''{
	for p in getPlacements.placements {
		(p.cluster): kube.#Apply & {
			$params: {
				value:   object
				cluster: p.cluster
			}
		}
	}
}'''),
		},
	},
	imports=["vela/kube", "vela/op"],
))
