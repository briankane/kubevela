// widget, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1beta1Widget = defineComponent({
	name: "widget",
	description: "widget-kit-inline v1beta1 preview Widget (line disabled).",
	params: decl({
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {
				line: "v1beta1",
			},
		}),
	},
});
