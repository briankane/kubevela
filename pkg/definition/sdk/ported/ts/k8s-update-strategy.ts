// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "k8s-update-strategy",
	helpers: {
		// The rolling update bounds, each defaulted when left out.
		"#Rolling": {
			maxSurge: cue("*\"25%\" | string"),
			maxUnavailable: cue("*\"25%\" | string"),
			partition: cue("*0 | int"),
		},
	},
	spec: {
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
		[Let("s")]: p.strategy,
		[Let("target")]: p.targetKind,
		[Let("rolling")]: cue("#Rolling \u0026 {if s.rollingStrategy != _|_ {s.rollingStrategy}}"),
		patch: {
			spec: {
				[If(and(eq(cue("target"), "Deployment"), ne(cue("s.type"), "OnDelete")))]: {
					[Doc("strategy")]: "+patchStrategy=retainKeys",
					strategy: {
						type: cue("s.type"),
						[If(eq(cue("s.type"), "RollingUpdate"))]: {
							rollingUpdate: {
								maxSurge: cue("rolling.maxSurge"),
								maxUnavailable: cue("rolling.maxUnavailable"),
							},
						},
					},
				},
				[If(and(eq(cue("target"), "StatefulSet"), ne(cue("s.type"), "Recreate")))]: {
					[Doc("updateStrategy")]: "+patchStrategy=retainKeys",
					updateStrategy: {
						type: cue("s.type"),
						[If(eq(cue("s.type"), "RollingUpdate"))]: {
							rollingUpdate: {
								partition: cue("rolling.partition"),
							},
						},
					},
				},
				[If(and(eq(cue("target"), "DaemonSet"), ne(cue("s.type"), "Recreate")))]: {
					[Doc("updateStrategy")]: "+patchStrategy=retainKeys",
					updateStrategy: {
						type: cue("s.type"),
						[If(eq(cue("s.type"), "RollingUpdate"))]: {
							rollingUpdate: {
								maxSurge: cue("rolling.maxSurge"),
								maxUnavailable: cue("rolling.maxUnavailable"),
							},
						},
					},
				},
			},
		},
	},
}));
