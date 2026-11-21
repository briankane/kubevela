// export-data, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "export-data",
	imports: ["vela/kube", "vela/op"],
	spec: {
		description: "Export data to clusters specified by topology.",
		category: "Application Delivery",
		scope: "Application",
		params: decl({
			"name": t.string().describe("Specify the name of the export destination").optional(),
			"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
			"kind": t.enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
			"data": t.cue("{}").describe("Specify the data to export"),
			"topology": t.string().describe("Specify the topology to export").optional(),
		}),
		run: {
			object: cue(String.raw`{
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
}`),
			getPlacements: cue(String.raw`op.#GetPlacementsFromTopologyPolicies & {
	policies: *[] | [...string]
	if params.topology.value != _|_ {
		policies: [params.topology.value]
	}
}`),
			apply: cue(String.raw`{
	for p in getPlacements.placements {
		(p.cluster): kube.#Apply & {
			$params: {
				value:   object
				cluster: p.cluster
			}
		}
	}
}`),
		},
	},
}));
