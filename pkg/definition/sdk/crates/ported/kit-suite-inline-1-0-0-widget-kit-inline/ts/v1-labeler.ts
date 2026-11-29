// labeler, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1Labeler = defineTrait({
	name: "labeler",
	description: "Adds widget-kit-inline labels to the component's workload.",
	alias: "",
	params: decl({
		"tier": paramOf(oneOf("bronze", stringType)).describe("Value of the kitinline.example.com/tier label").default("bronze"),
	}),
	podDisruptive: false,
	patch: {
		metadata: {
			labels: {
				"kitinline.example.com/tier": p.tier,
				"kitinline.example.com/labeled-by": "widget-kit-inline-v1-labeler",
			},
		},
	},
});
