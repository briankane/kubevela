// labeler, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1Labeler = defineTrait({
	name: "labeler",
	description: "Adds gadget-kit-inline labels to the component's workload.",
	alias: "",
	params: decl({
	}),
	podDisruptive: false,
	patch: {
		metadata: {
			labels: {
				"kitinline.example.com/labeled-by": "gadget-kit-inline-v1-labeler",
			},
		},
	},
});
