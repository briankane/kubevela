// note, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Note = defineComponent({
	name: "note",
	description: "A note.",
	params: decl({
		"text": paramOf(oneOf("$HOME", stringType)).default("$HOME"),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				text: p.text,
			},
		}),
	},
});
