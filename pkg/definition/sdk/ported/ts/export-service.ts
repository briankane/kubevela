// export-service, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, fmt, For, If, key, Let, listType, local, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { endpoints, service } from "../../ts/kinds";
import { kube, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const getPlacements = local("getPlacements");
const meta = local("meta");
const o = local("o");
const objects = local("objects");
const p_ = local("p");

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
			service({
				metadata: meta,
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
			}),
			endpoints({
				metadata: meta,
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
			}),
		],
		getPlacements: all(op.GetPlacementsFromTopologyPolicies, {
			policies: listType(stringType).default([]),
			[If(p.topology.isSet())]: {
				policies: [
					p.topology,
				],
			},
		}),
		apply: {
			[For("p", getPlacements.placements)]: {
				[For("o", objects)]: {
					[key(fmt`${p_.cluster}-${o.kind}`)]: call(kube.Apply, {
						value: o,
						cluster: p_.cluster,
					}),
				},
			},
		},
	},
}));
