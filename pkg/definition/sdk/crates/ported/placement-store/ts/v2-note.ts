// note, decompiled by structured.DecompileCrate.
import { context, decl, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v2Note = defineComponent({
	name: "note",
	description: "Placement e2e component.",
	params: decl({
		"message": paramOf(oneOf("v2", stringType)).default("v2"),
	}),
	workload: {
		definition: configMap({}),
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
