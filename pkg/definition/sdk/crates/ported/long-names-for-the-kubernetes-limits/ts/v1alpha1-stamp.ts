// stamp, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1alpha1Stamp = defineTrait({
	name: "stamp",
	description: "A trait with a long installed name.",
	params: decl({
	}),
	appliesTo: [
		"*",
	],
	patch: {
		metadata: {
			labels: {
				stamped: "yes",
			},
		},
	},
});
