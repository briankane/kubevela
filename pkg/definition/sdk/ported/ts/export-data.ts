// export-data, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, key, Let, listType, local, ne, not, or, paramOf, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { kube, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const getPlacements = local("getPlacements");
const object = local("object");
const p_ = local("p");

console.log(defineWorkflowStep({
	name: "export-data",
	imports: ["vela/kube", "vela/op"],
	description: "Export data to clusters specified by topology.",
	category: "Application Delivery",
	scope: "Application",
	params: decl({
		"name": t.string().describe("Specify the name of the export destination").optional(),
		"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
		"kind": t.enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
		"data": paramOf({}).describe("Specify the data to export"),
		"topology": t.string().describe("Specify the topology to export").optional(),
	}),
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
				[key(p_.cluster)]: call(kube.Apply, {
					value: object,
					cluster: p_.cluster,
				}),
			},
		},
	},
}));
