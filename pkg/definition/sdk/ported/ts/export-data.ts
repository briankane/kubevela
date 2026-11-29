// export-data, generated from its CUE by structured.GenerateSDK.
import { call, context, decl, eq, If, key, listType, local, objFor, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { kube, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const getPlacements = op.GetPlacementsFromTopologyPolicies.result("getPlacements");
const object = local("object");

console.log(defineWorkflowStep({
	name: "export-data",
	imports: ["vela/kube", "vela/op"],
	description: "Export data to clusters specified by topology.",
	params: decl({
		"name": t.string().describe("Specify the name of the export destination").optional(),
		"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
		"kind": t.enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
		"data": paramOf({}).describe("Specify the data to export"),
		"topology": t.string().describe("Specify the topology to export").optional(),
	}),
	category: "Application Delivery",
	scope: "Application",
	run: {
		object: {
			apiVersion: "v1",
			kind: p.kind,
			metadata: {
				namespace: stringType.default(ctx.namespace),
				name: stringType.default(ctx.name),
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
					[key(placement.cluster)]: call(kube.Apply, {
						cluster: placement.cluster,
						value: object,
					}),
				}))),
		},
	},
}));
