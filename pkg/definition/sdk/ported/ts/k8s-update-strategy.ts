// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
import { and, context, decl, def, eq, If, intType, Let, local, marked, ne, oneOf, optional, paramOf, paramRefs, spread, stringType, t } from "../../ts/typed";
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
		[Let("rolling")]: rolling.with({
			[If(s.rollingStrategy.isSet())]: {
				...spread(s.rollingStrategy),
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
	type: marked(oneOf("Recreate", "OnDelete").default("RollingUpdate")).usage("Specify the strategy type"),
	[optional("rollingStrategy")]: marked(rolling).usage("Specify the parameters of rollong update strategy"),
}).describe("Specify the strategy of update"),
	}),
	patch: {
		spec: {
			[If(and(eq(target, "Deployment"), ne(s.type, "OnDelete")))]: {
				strategy: marked({
					type: s.type,
					[If(eq(s.type, "RollingUpdate"))]: {
						rollingUpdate: {
							maxSurge: rolling_.maxSurge,
							maxUnavailable: rolling_.maxUnavailable,
						},
					},
				}).patchStrategy("retainKeys"),
			},
			[If(and(eq(target, "StatefulSet"), ne(s.type, "Recreate")))]: {
				updateStrategy: marked({
					type: s.type,
					[If(eq(s.type, "RollingUpdate"))]: {
						rollingUpdate: {
							partition: rolling_.partition,
						},
					},
				}).patchStrategy("retainKeys"),
			},
			[If(and(eq(target, "DaemonSet"), ne(s.type, "Recreate")))]: {
				updateStrategy: marked({
					type: s.type,
					[If(eq(s.type, "RollingUpdate"))]: {
						rollingUpdate: {
							maxSurge: rolling_.maxSurge,
							maxUnavailable: rolling_.maxUnavailable,
						},
					},
				}).patchStrategy("retainKeys"),
			},
		},
	},
}));
