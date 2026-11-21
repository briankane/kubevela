// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "k8s-update-strategy",
	prelude: String.raw`// The rolling update bounds, each defaulted when left out.
#Rolling: {
	maxSurge:       *"25%" | string
	maxUnavailable: *"25%" | string
	partition:      *0 | int
}
`,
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
			spec: cue(String.raw`{
	if target == "Deployment" && s.type != "OnDelete" {
		// +patchStrategy=retainKeys
		strategy: {
			type: s.type
			if s.type == "RollingUpdate" {
				rollingUpdate: {
					maxSurge:       rolling.maxSurge
					maxUnavailable: rolling.maxUnavailable
				}
			}
		}
	}
	if target == "StatefulSet" && s.type != "Recreate" {
		// +patchStrategy=retainKeys
		updateStrategy: {
			type: s.type
			if s.type == "RollingUpdate" {
				rollingUpdate: partition: rolling.partition
			}
		}
	}
	if target == "DaemonSet" && s.type != "Recreate" {
		// +patchStrategy=retainKeys
		updateStrategy: {
			type: s.type
			if s.type == "RollingUpdate" {
				rollingUpdate: {
					maxSurge:       rolling.maxSurge
					maxUnavailable: rolling.maxUnavailable
				}
			}
		}
	}
}`),
		},
	},
}));
