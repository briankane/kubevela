// export-data, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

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
			object: {
				apiVersion: "v1",
				kind: p.kind,
				metadata: {
					namespace: cue("*context.namespace | string"),
					name: cue("*context.name | string"),
					[If(p.name.isSet())]: {
						name: p.name,
					},
					[If(p.namespace.isSet())]: {
						namespace: p.namespace,
					},
				},
				[If(eq(p.kind, "ConfigMap"))]: {
					data: p.data,
				},
				[If(eq(p.kind, "Secret"))]: {
					stringData: p.data,
				},
			},
			getPlacements: all(cue("op.#GetPlacementsFromTopologyPolicies"), {
				policies: cue("*[] | [...string]"),
				[If(p.topology.isSet())]: {
					policies: [
						p.topology,
					],
				},
			}),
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
