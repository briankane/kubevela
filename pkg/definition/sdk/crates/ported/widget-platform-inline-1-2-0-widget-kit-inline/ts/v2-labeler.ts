// labeler, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v2Labeler = defineTrait({
	name: "labeler",
	description: "widget-kit-inline v2 labeler: tier label plus a line label.",
	params: decl({
		"tier": paramOf(oneOf("silver", stringType)).default("silver"),
	}),
	podDisruptive: false,
	patch: {
		metadata: {
			labels: {
				"kitinline.example.com/tier": p.tier,
				"kitinline.example.com/line": "v2",
				"kitinline.example.com/labeled-by": "widget-kit-inline-v2-labeler",
			},
		},
	},
});
