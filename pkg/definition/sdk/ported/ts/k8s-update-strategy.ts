// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, intType, Let, local, ne, not, or, paramRefs, patchStrategy, rawParam, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const rolling = local("rolling");
const s = local("s");
const target = local("target");

console.log(defineTrait({
	name: "k8s-update-strategy",
	helpers: {
		// The rolling update bounds, each defaulted when left out.
		"#Rolling": {
			maxSurge: stringType.default("25%"),
			maxUnavailable: stringType.default("25%"),
			partition: intType.default(0),
		},
	},
	more: {
		[Let("s")]: p.strategy,
		[Let("target")]: p.targetKind,
		[Let("rolling")]: cue("#Rolling \u0026 {if s.rollingStrategy != _|_ {s.rollingStrategy}}"),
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
		"strategy": t.cue(String.raw`{
	// +usage=Specify the strategy type
	type: *"RollingUpdate" | "Recreate" | "OnDelete"
	// +usage=Specify the parameters of rollong update strategy
	rollingStrategy?: #Rolling
}`).describe("Specify the strategy of update"),
	}),
	patch: {
		spec: {
			[If(and(eq(target, "Deployment"), ne(s.type, "OnDelete")))]: {
				[Doc("strategy")]: patchStrategy("retainKeys"),
				strategy: {
					type: s.type,
					[If(eq(s.type, "RollingUpdate"))]: {
						rollingUpdate: {
							maxSurge: rolling.maxSurge,
							maxUnavailable: rolling.maxUnavailable,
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
							partition: rolling.partition,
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
							maxSurge: rolling.maxSurge,
							maxUnavailable: rolling.maxUnavailable,
						},
					},
				},
			},
		},
	},
}));
