// labeler, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v2Labeler = defineTrait({
	name: "labeler",
	description: "widget-kit v2 labeler: tier label plus a line label.",
	params: decl({
		"tier": paramOf(oneOf("silver", stringType)).default("silver"),
	}),
	podDisruptive: false,
	patch: {
		metadata: {
			labels: {
				"kit.example.com/tier": p.tier,
				"kit.example.com/line": "v2",
				"kit.example.com/labeled-by": "widget-kit-v2-labeler",
			},
		},
	},
});
