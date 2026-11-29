// sized, decompiled by structured.DecompileCrate.
import { context, decl, floatType, fmt, intType, oneOf, paramOf, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Sized = defineComponent({
	name: "sized",
	description: "Defaults past what a float holds.",
	params: decl({
		"big": paramOf(oneOf(9007199254740993n, intType)).default(9007199254740993n),
		"neg": t.int().default(-7),
		"frac": paramOf(oneOf(0.25, floatType)).default(0.25),
		"min": paramOf(intType.min(-9223372036854775808n)),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				big: fmt`${p.big}`,
				neg: fmt`${p.neg}`,
				frac: fmt`${p.frac}`,
			},
		}),
	},
});
