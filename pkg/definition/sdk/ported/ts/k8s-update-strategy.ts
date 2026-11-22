// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, embed, eq, For, If, intType, Let, local, ne, not, oneOf, optional, or, paramOf, paramRefs, patchStrategy, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const rolling = def("Rolling");
const rolling_ = local("rolling");
const s = local("s");
const target = local("target");

console.log(defineTrait({
	name: "k8s-update-strategy",
	helpers: {
		// The rolling update bounds, each defaulted when left out.
		[rolling]: {
			maxSurge: stringType.default("25%"),
			maxUnavailable: stringType.default("25%"),
			partition: intType.default(0),
		},
	},
	more: {
		[Let("s")]: p.strategy,
		[Let("target")]: p.targetKind,
		[Let("rolling")]: all(rolling, {
			[If(s.rollingStrategy.isSet())]: {
				[embed()]: s.rollingStrategy,
			},
		}),
	},
	description: "Set k8s update strategy for Deployment/DaemonSet/StatefulSet",
	alias: "",
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	],
	conflictsWith: [],
	workloadRefPath: "",
	params: decl({
		"targetAPIVersion": t.string().describe("Specify the apiVersion of target").default("apps/v1"),
		"targetKind": t.enum("Deployment", "StatefulSet", "DaemonSet").describe("Specify the kind of target").default("Deployment"),
		"strategy": paramOf({
	[Doc("type")]: usage("Specify the strategy type"),
	type: oneOf("Recreate", "OnDelete").default("RollingUpdate"),
	[Doc(optional("rollingStrategy"))]: usage("Specify the parameters of rollong update strategy"),
	[optional("rollingStrategy")]: rolling,
}).describe("Specify the strategy of update"),
	}),
	patch: {
		spec: {
			[If(and(eq(target, "Deployment"), ne(s.type, "OnDelete")))]: {
				[Doc("strategy")]: patchStrategy("retainKeys"),
				strategy: {
					type: s.type,
					[If(eq(s.type, "RollingUpdate"))]: {
						rollingUpdate: {
							maxSurge: rolling_.maxSurge,
							maxUnavailable: rolling_.maxUnavailable,
						},
					},
				},
			},
			[If(and(eq(target, "StatefulSet"), ne(s.type, "Recreate")))]: {
				[Doc("updateStrategy")]: patchStrategy("retainKeys"),
				updateStrategy: {
					type: s.type,
					[If(eq(s.type, "RollingUpdate"))]: {
						rollingUpdate: {
							partition: rolling_.partition,
						},
					},
				},
			},
			[If(and(eq(target, "DaemonSet"), ne(s.type, "Recreate")))]: {
				[Doc("updateStrategy")]: patchStrategy("retainKeys"),
				updateStrategy: {
					type: s.type,
					[If(eq(s.type, "RollingUpdate"))]: {
						rollingUpdate: {
							maxSurge: rolling_.maxSurge,
							maxUnavailable: rolling_.maxUnavailable,
						},
					},
				},
			},
		},
	},
}));
