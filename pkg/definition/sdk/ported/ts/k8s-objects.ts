// k8s-objects, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "component",
	name: "k8s-objects",
	helpers: {
		// Objects is a component whose objects are given as properties: the first is
		// the output and the rest are outputs, numbered from one. Each definition gives
		// the objects param its type.
		[Let("Objects")]: all(cue("definition.#Component"), {
			params: {
				objects: {},
			},
			workload: {
				type: "autodetects.core.oam.dev",
				resource: cue(String.raw`{
	if params.objects.value != _|_ if len(params.objects.value) > 0 {
		params.objects.value[0]
	}
	...
}`),
			},
			outputs: cue(String.raw`{
	if params.objects.value != _|_ for i, v in params.objects.value if i > 0 {
		"objects-\(i)": resource: v
	}
}`),
		}),
	},
	spec: all(cue("Objects"), {
		description: "K8s-objects allow users to specify raw K8s objects in properties",
		params: decl({
			"objects": t.cue("[...{}]"),
		}),
	}),
}));
