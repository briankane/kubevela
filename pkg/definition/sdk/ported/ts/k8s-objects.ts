// k8s-objects, generated from its CUE by structured.GenerateSDK.
import { at, componentSchema, context, decl, fmt, gt, If, key, len, Let, listType, local, objForKV, onlyIf, open, paramOf, paramRefs, spread } from "../../ts/typed";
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
		[Let("Objects")]: componentSchema.with({
			params: {
				objects: {},
			},
			workload: {
				type: "autodetects.core.oam.dev",
				resource: open({
					[If(p.objects.isSet())]: {
						[If(gt(len(p.objects), 0))]: {
							...spread(at(p.objects, 0)),
						},
					},
				}),
			},
			outputs: {
				...spread(onlyIf(p.objects.isSet(), objForKV(p.objects, (key_, object) => onlyIf(gt(key_, 0), {
						[key(fmt`objects-${key_}`)]: {
							resource: object,
						},
					})))),
			},
		}),
	},
	with: [objects],
	description: "K8s-objects allow users to specify raw K8s objects in properties",
	params: decl({
		"objects": paramOf(listType({})),
	}),
}));
