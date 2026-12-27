// export-data, generated from its CUE by structured.GenerateSDK.
import { at, call, context, decl, eq, fail, firstOf, fmt, hidden, If, key, listFor, listType, local, objFor, onlyIf, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { kube, op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const clusters = hidden("clusters");
const environment = hidden("environment");
const getPlacements = op.GetPlacementsFromTopologyPolicies.result("getPlacements");
const object = local("object");

console.log(defineWorkflowStep({
	name: "export-data",
	imports: ["vela/kube", "vela/op"],
	description: "Export data to clusters specified by topology.",
	params: decl({
		"name": t.string().describe("Specify the name of the export destination").optional(),
		"environment": t.string().describe("The project's environment to export to, on all its clusters, in place of a namespace and topology").optional(),
		"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
		"kind": t.enum("ConfigMap", "Secret").describe("Specify the kind of the export destination").default("ConfigMap"),
		"data": paramOf({}).describe("Specify the data to export"),
		"topology": t.string().describe("Specify the topology to export").optional(),
	}),
	category: "Application Delivery",
	scope: "Application",
	idempotent: true,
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
				[If(p.environment.isSet())]: {
					namespace: environment.namespace,
				},
			},
			[If(eq(p.kind, "ConfigMap"))]: {
				data: p.data,
			},
			[If(eq(p.kind, "Secret"))]: {
				stringData: p.data,
			},
		},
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
					[key(cluster)]: call(kube.Apply, {
						cluster: cluster,
						value: object,
					}),
				}))),
		},
	},
}));
