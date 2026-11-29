// widget, decompiled by structured.DecompileCrate.
import { context, decl, fmt, intType, oneOf, paramOf, paramRefs, t } from "../../../../ts/typed";
import { defineComponent } from "../../../../ts/roles";
import { configMap } from "../../../../ts/kinds";

const p = paramRefs();
const ctx = context();

export const v1Widget = defineComponent({
	name: "widget",
	description: "widget-kit-inline v1 Widget: a Widget custom resource plus a ConfigMap card.",
	params: decl({
		"color": t.enum("blue", "red", "green").describe("Widget colour").default("blue"),
		"replicas": paramOf(oneOf(1, intType.min(1).max(3))).describe("Replica count recorded on the Widget").default(1),
	}),
	outputs: {
		card: {
			resource: configMap({
				metadata: {
					name: fmt`${ctx.name}-card`,
				},
				data: {
					crate: "widget-kit-inline",
					line: "v1",
					color: p.color,
				},
			}),
		},
	},
	workload: {
		type: "autodetects.core.oam.dev",
		resource: {
			apiVersion: "kitinline.example.com/v1alpha1",
			kind: "Widget",
			metadata: {
				name: ctx.name,
			},
			spec: {
				apiLine: "v1",
				classRef: "widget-kit-inline-v1-standard",
				color: p.color,
				replicas: p.replicas,
			},
		},
	},
});
