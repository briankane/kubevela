// labeler, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1Labeler = defineTrait({
	name: "labeler",
	description: "Adds widget-kit labels to the component's workload.",
	alias: "",
	params: decl({
		"tier": paramOf(oneOf("bronze", stringType)).describe("Value of the kit.example.com/tier label").default("bronze"),
	}),
	podDisruptive: false,
	patch: {
		metadata: {
			labels: {
				"kit.example.com/tier": p.tier,
				"kit.example.com/labeled-by": "widget-kit-v1-labeler",
			},
		},
	},
});
