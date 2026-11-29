// note, decompiled by structured.DecompileCrate.
import { context, decl, fmt, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineTrait } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Note = defineTrait({
	name: "note",
	description: "Writes a ConfigMap note next to the component.",
	params: decl({
		"text": paramOf(oneOf("noted by widget-kit-inline v1", stringType)).describe("Text stored in the note").default("noted by widget-kit-inline v1"),
	}),
	outputs: {
		note: {
			resource: configMap({
				metadata: {
					name: fmt`${ctx.name}-note`,
				},
				data: {
					text: p.text,
				},
			}),
		},
	},
	podDisruptive: false,
});
