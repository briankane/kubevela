// k8s-objects, generated from its CUE by structured.GenerateSDK.
import { at, boolType, closed, componentSchema, context, decl, fmt, gt, If, key, len, Let, listType, local, marked, objForKV, onlyIf, open, optional, paramOf, paramRefs, spread, stringType } from "../../ts/typed";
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
		"kstatus": paramOf(closed({
	enabled: marked(boolType.default(false)).usage("Switch kstatus health on. Off by default here; a crate's auxiliary tiers have it on unless their kstatus block sets enabled: false."),
	strict: marked(boolType.default(false)).usage("For kinds kstatus has no rules for, wait for Ready=True, Established=True or an observed generation that has caught up. kstatus otherwise calls such an object healthy before its controller has reported anything"),
	[optional("exclude")]: marked(listType({
		[optional("output")]: stringType,
		[optional("group")]: stringType,
		[optional("kind")]: stringType,
		[optional("name")]: stringType,
	})).usage("Objects not checked. An entry matches an object when every field it sets matches: the output name (output, objects-1, ...), group, kind or name"),
})).describe("Judge the objects' health with kstatus, the readiness rules kubectl and Flux use. Without it the component is healthy once its objects are applied").optional(),
	}),
	// Healthy once applied, unless the kstatus parameter switches kstatus on.
	status: {
		healthy: true,
		[If(p.kstatus.isSet())]: {
			kstatus: p.kstatus,
		},
	},
}));
