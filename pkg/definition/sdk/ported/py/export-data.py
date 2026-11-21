"""export-data, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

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
			"object": cue(r'''{
	apiVersion: "v1"
	kind:       params.kind.value
	metadata: {
		namespace: *context.namespace | string
		name:      *context.name | string
		if params.name.value != _|_ {
			name: params.name.value
		}
		if params.namespace.value != _|_ {
			namespace: params.namespace.value
		}
	}
	if params.kind.value == "ConfigMap" {
		data: params.data.value
	}
	if params.kind.value == "Secret" {
		stringData: params.data.value
	}
}'''),
			"getPlacements": cue(r'''op.#GetPlacementsFromTopologyPolicies & {
	policies: *[] | [...string]
	if params.topology.value != _|_ {
		policies: [params.topology.value]
	}
}'''),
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
