// nullable, decompiled by structured.DecompileCrate.
import { context, decl, If, ne, objectType, oneOf, paramOf, paramRefs, stringType } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Nullable = defineComponent({
	name: "nullable",
	description: "Parameters defaulting to null.",
	params: decl({
		"name": paramOf(oneOf(null, stringType)).default(null),
		"limits": paramOf(oneOf(null, objectType)).default(null),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			[If(ne(p.name, null))]: {
				data: {
					name: p.name,
				},
			},
		}),
	},
});
