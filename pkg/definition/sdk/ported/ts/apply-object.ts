// apply-object, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, objectType, or, paramOf, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { kube } from "../../ts/providers";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "apply-object",
	imports: ["vela/kube"],
	description: "Apply raw kubernetes objects for your workflow steps",
	category: "Resource Management",
	params: decl({
		"value": paramOf(objectType).describe("Specify Kubernetes native resource object to be applied"),
		"cluster": t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	}),
	run: {
		apply: call(kube.Apply, {
			value: p.value,
			cluster: p.cluster,
		}),
	},
}));
