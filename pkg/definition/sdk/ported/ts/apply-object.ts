// apply-object, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "apply-object",
	imports: ["vela/kube"],
	spec: {
		description: "Apply raw kubernetes objects for your workflow steps",
		category: "Resource Management",
		params: decl({
			"value": t.cue("{...}").describe("Specify Kubernetes native resource object to be applied"),
			"cluster": t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		}),
		run: {
			apply: cue(String.raw`kube.#Apply & {
	$params: {value: params.value.value, cluster: params.cluster.value}
}`),
		},
	},
}));
