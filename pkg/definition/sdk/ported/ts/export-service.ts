// export-service, generated from its CUE by structured.GenerateSDK.
import { at, call, context, decl, fail, firstOf, fmt, hidden, If, key, listFor, listType, local, objFor, onlyIf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { endpoints, service } from "../../ts/kinds";
import { kube, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const clusters = hidden("clusters");
const environment = hidden("environment");
const getPlacements = op.GetPlacementsFromTopologyPolicies.result("getPlacements");
const meta = local("meta");
const objects = local("objects");

console.log(defineWorkflowStep({
	name: "export-service",
	imports: ["vela/kube", "vela/op"],
	description: "Export service to clusters specified by topology.",
	params: decl({
		"name": t.string().describe("Specify the name of the export destination").optional(),
		"environment": t.string().describe("The project's environment to export to, on all its clusters, in place of a namespace and topology").optional(),
		"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
		"ip": t.string().describe("Specify the ip to be export"),
		"port": t.int().describe("Specify the port to be used in service"),
		"targetPort": t.int().describe("Specify the port to be export"),
		"topology": t.string().describe("Specify the topology to export").optional(),
	}),
	category: "Application Delivery",
	scope: "Application",
	idempotent: true,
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
			[If(p.environment.isSet())]: {
				namespace: environment.namespace,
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
		[environment]: firstOf(onlyIf(p.environment.isUnset(), {
			namespace: "",
			clusters: [],
		}), onlyIf(at(ctx.project.environments, p.environment).isSet(), at(ctx.project.environments, p.environment)), fail(fmt`the project has no environment ${p.environment}`)),
		getPlacements: op.GetPlacementsFromTopologyPolicies.with({
			policies: listType(stringType).default([]),
			[If(p.topology.isSet())]: {
				policies: [
					p.topology,
				],
			},
		}),
		// Every cluster of the environment, or those of the topology.
		[clusters]: firstOf(onlyIf(p.environment.isSet(), environment.clusters), [
			listFor(getPlacements.placements, (placement) => placement.cluster),
		]),
		apply: {
			...spread(objFor(clusters, (cluster) => ({
					...spread(objFor(objects, (object) => ({
							[key(fmt`${cluster}-${object.kind}`)]: call(kube.Apply, {
								cluster: cluster,
								value: object,
							}),
						}))),
				}))),
		},
	},
}));
