// labeler, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1Labeler = defineTrait({
	name: "labeler",
	description: "Adds gadget-kit labels to the component's workload.",
	alias: "",
	params: decl({
	}),
	podDisruptive: false,
	patch: {
		metadata: {
			labels: {
				"kit.example.com/labeled-by": "gadget-kit-v1-labeler",
			},
		},
	},
});
