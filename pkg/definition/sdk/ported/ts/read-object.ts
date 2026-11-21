// read-object, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "read-object",
	imports: ["vela/kube"],
	spec: {
		description: "Read Kubernetes objects from cluster for your workflow steps",
		category: "Resource Management",
		params: decl({
			"apiVersion": t.string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
			"kind": t.string().describe("Specify the kind of the object, defaults to Application").default("Application"),
			"name": t.string().describe("Specify the name of the object"),
			"namespace": t.string().describe("The namespace of the resource you want to read").default("default"),
			"cluster": t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		}),
		run: {
			output: cue(String.raw`kube.#Read & {
	$params: {
		cluster: params.cluster.value
		value: {
			apiVersion: params.apiVersion.value
			kind:       params.kind.value
			metadata: {
				name:      params.name.value
				namespace: params.namespace.value
			}
		}
	}
}`),
		},
	},
}));
