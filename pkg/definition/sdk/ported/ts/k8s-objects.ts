// k8s-objects, generated from its CUE by structured.GenerateSDK.
import { all, and, at, call, Clause, clauses, componentSchema, context, cue, decl, Doc, each, embed, eq, fmt, For, gt, If, key, len, Let, listType, local, ne, not, open, or, paramOf, paramRefs, rawParam, t } from "../../ts/typed";
import { defineComponent } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const objects = local("Objects");
const i = local("i");
const v = local("v");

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
				resource: open({
					[clauses(If(p.objects.isSet()), If(gt(len(p.objects), 0)))]: {
						[embed()]: at(p.objects, 0),
					},
				}),
			},
			outputs: {
				[clauses(If(p.objects.isSet()), For("i, v", p.objects), If(gt(i, 0)))]: {
					[key(fmt`objects-${i}`)]: {
						resource: v,
					},
				},
			},
		}),
	},
	with: [objects],
	description: "K8s-objects allow users to specify raw K8s objects in properties",
	params: decl({
		"objects": paramOf(listType({})),
	}),
}));
