// scaler, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "scaler",
	spec: {
		description: "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		podDisruptive: false,
		appliesTo: [
			"deployments.apps",
			"statefulsets.apps",
		],
		params: decl({
			"replicas": t.int().describe("Specify the number of workload").default(1),
		}),
		[Doc("patch")]: "+patchStrategy=retainKeys",
		patch: {
			spec: {
				replicas: p.replicas,
			},
		},
	},
}));
