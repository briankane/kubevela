// export-service, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, listType, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "export-service",
	imports: ["vela/kube", "vela/op"],
	description: "Export service to clusters specified by topology.",
	category: "Application Delivery",
	scope: "Application",
	params: decl({
		"name": t.string().describe("Specify the name of the export destination").optional(),
		"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
		"ip": t.string().describe("Specify the ip to be export"),
		"port": t.int().describe("Specify the port to be used in service"),
		"targetPort": t.int().describe("Specify the port to be export"),
		"topology": t.string().describe("Specify the topology to export").optional(),
	}),
	run: {
		meta: {
			name: stringType.default(ctx.name),
			namespace: stringType.default(ctx.namespace),
			[If(p.name.isSet())]: {
				name: p.name,
			},
			[If(p.namespace.isSet())]: {
				namespace: p.namespace,
			},
		},
		objects: [
			{
				apiVersion: "v1",
				kind: "Service",
				metadata: cue("meta"),
				spec: {
					type: "ClusterIP",
					ports: [
						{
							protocol: "TCP",
							port: p.port,
							targetPort: p.targetPort,
						},
					],
				},
			},
			{
				apiVersion: "v1",
				kind: "Endpoints",
				metadata: cue("meta"),
				subsets: [
					{
						addresses: [
							{
								ip: p.ip,
							},
						],
						ports: [
							{
								port: p.targetPort,
							},
						],
					},
				],
			},
		],
		getPlacements: all(cue("op.#GetPlacementsFromTopologyPolicies"), {
			policies: listType(stringType).default([]),
			[If(p.topology.isSet())]: {
				policies: [
					p.topology,
				],
			},
		}),
		apply: cue(String.raw`{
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
}`),
	},
}));
