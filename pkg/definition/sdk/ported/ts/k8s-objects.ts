// k8s-objects, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, componentSchema, context, cue, decl, Doc, each, eq, For, If, Let, listType, local, ne, not, or, paramOf, paramRefs, rawParam, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const objects = local("Objects");

console.log(defineComponent({
	name: "k8s-objects",
	helpers: {
		// Objects is a component whose objects are given as properties: the first is
		// the output and the rest are outputs, numbered from one. Each definition gives
		// the objects param its type.
		[Let("Objects")]: all(componentSchema, {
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
	with: [objects],
	description: "K8s-objects allow users to specify raw K8s objects in properties",
	params: decl({
		"objects": paramOf(listType({})),
	}),
}));
