// export-service, generated from its CUE by structured.GenerateSDK.
import { call, context, decl, fmt, If, key, listType, local, objFor, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { endpoints, service } from "../../ts/kinds";
import { kube, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const getPlacements = op.GetPlacementsFromTopologyPolicies.result("getPlacements");
const meta = local("meta");
const objects = local("objects");

console.log(defineWorkflowStep({
	name: "export-service",
	imports: ["vela/kube", "vela/op"],
	description: "Export service to clusters specified by topology.",
	params: decl({
		"name": t.string().describe("Specify the name of the export destination").optional(),
		"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
		"ip": t.string().describe("Specify the ip to be export"),
		"port": t.int().describe("Specify the port to be used in service"),
		"targetPort": t.int().describe("Specify the port to be export"),
		"topology": t.string().describe("Specify the topology to export").optional(),
	}),
	category: "Application Delivery",
	scope: "Application",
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
		getPlacements: op.GetPlacementsFromTopologyPolicies.with({
			policies: listType(stringType).default([]),
			[If(p.topology.isSet())]: {
				policies: [
					p.topology,
				],
			},
		}),
		apply: {
			...spread(objFor(getPlacements.placements, (placement) => ({
					...spread(objFor(objects, (object) => ({
							[key(fmt`${placement.cluster}-${object.kind}`)]: call(kube.Apply, {
								cluster: placement.cluster,
								value: object,
							}),
						}))),
				}))),
		},
	},
}));
