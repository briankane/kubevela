// widget, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v2Widget = defineComponent({
	name: "widget",
	description: "widget-kit-inline v2 Widget (size-based, premium class).",
	alias: "",
	params: decl({
		"size": t.enum("S", "M", "L").describe("Widget size"),
	}),
	workload: {
		type: "autodetects.core.oam.dev",
		resource: {
			apiVersion: "kitinline.example.com/v1alpha1",
			kind: "Widget",
			metadata: {
				name: ctx.name,
			},
			spec: {
				apiLine: "v2",
				classRef: "widget-kit-inline-v2-premium",
				size: p.size,
			},
		},
	},
});
