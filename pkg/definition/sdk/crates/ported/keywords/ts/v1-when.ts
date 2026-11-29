// when, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1When = defineTrait({
	name: "when",
	description: "A trait named when.",
	params: decl({
		"return": paramOf(oneOf("r", stringType)).default("r"),
	}),
	appliesTo: [
		"*",
	],
	patch: {
		metadata: {
			labels: {
				"keywords/when": p.return,
			},
		},
	},
});
