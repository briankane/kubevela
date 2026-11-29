// widget, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Widget = defineComponent({
	name: "widget",
	description: "",
	alias: "",
	params: decl({
	}),
	workload: {
		definition: configMap({}),
		resource: configMap({
			metadata: {
				name: ctx.name,
			},
			data: {},
		}),
	},
});
