"""export-service, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"export-service",
	{
		"description": "Export service to clusters specified by topology.",
		"category": "Application Delivery",
		"scope": "Application",
		"params": decl({
			"name": string().describe("Specify the name of the export destination").optional(),
			"namespace": string().describe("Specify the namespace of the export destination").optional(),
			"ip": string().describe("Specify the ip to be export"),
			"port": integer().describe("Specify the port to be used in service"),
			"targetPort": integer().describe("Specify the port to be export"),
			"topology": string().describe("Specify the topology to export").optional(),
		}),
		"run": {
			"meta": {
				"name": cue("*context.name | string"),
				"namespace": cue("*context.namespace | string"),
				If(p.name.is_set()): {
					"name": p.name,
				},
				If(p.namespace.is_set()): {
					"namespace": p.namespace,
				},
			},
			"objects": [
				{
					"apiVersion": "v1",
					"kind": "Service",
					"metadata": cue("meta"),
					"spec": {
						"type": "ClusterIP",
						"ports": [
							{
								"protocol": "TCP",
								"port": p.port,
								"targetPort": p.targetPort,
							},
						],
					},
				},
				{
					"apiVersion": "v1",
					"kind": "Endpoints",
					"metadata": cue("meta"),
					"subsets": [
						{
							"addresses": [
								{
									"ip": p.ip,
								},
							],
							"ports": [
								{
									"port": p.targetPort,
								},
							],
						},
					],
				},
			],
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
		for o in objects {
			"\(p.cluster)-\(o.kind)": kube.#Apply & {
				$params: {
					value:   o
					cluster: p.cluster
				}
			}
		}
	}
}'''),
		},
	},
	imports=["vela/kube", "vela/op"],
))
