// scaler, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, patchStrategy, rawParam, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "scaler",
	more: {
		[Doc("patch")]: patchStrategy("retainKeys"),
	},
	description: "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
	],
	params: decl({
		"replicas": t.int().describe("Specify the number of workload").default(1),
	}),
	patch: {
		spec: {
			replicas: p.replicas,
		},
	},
}));
