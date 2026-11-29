// note, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Note = defineComponent({
	name: "note",
	description: "",
	alias: "",
	annotations: {
		"resource.oam.dev/placement": "runtime",
	},
	params: decl({
		"message": paramOf(oneOf("v1", stringType)).default("v1"),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				note: p.message,
			},
		}),
	},
});
