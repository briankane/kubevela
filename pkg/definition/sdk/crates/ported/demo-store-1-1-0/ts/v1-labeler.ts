// labeler, decompiled by structured.DecompileCrate.
import { context, decl, key, mapType, objForKV, paramOf, paramRefs, spread, stringType } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1Labeler = defineTrait({
	name: "labeler",
	description: "Adds labels to the component's rendered workload.",
	params: decl({
		"labels": paramOf(mapType(stringType)).describe("Labels merged onto the workload's metadata."),
	}),
	podDisruptive: false,
	appliesTo: [
		"*",
	],
	// A trait template uses "patch" to modify the component's output
	// in place, rather than "output" to render a new resource.
	patch: {
		metadata: {
			labels: {
				...spread(objForKV(p.labels, (key_, label) => ({
						[key(key_)]: label,
					}))),
			},
		},
	},
});
