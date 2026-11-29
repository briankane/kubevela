// widget, decompiled by structured.DecompileCrate.
package cratewidgetplatforminline110widgetkitinline

import io.kubevela.definitions.*

/** v1Widget publishes widget. */
fun v1Widget(): String = defineComponent(
	name = "widget",
	description = "widget-kit-inline v1 Widget: a Widget custom resource plus a ConfigMap card.",
	params = decl(obj(
		"color" to t.enum("blue", "red", "green").describe("Widget colour").default("blue"),
		"replicas" to paramOf(oneOf(1, intType.min(1).max(3))).describe("Replica count recorded on the Widget").default(1),
	)),
	outputs = obj(
		"card" to obj(
			"resource" to configMap(obj(
				"metadata" to obj(
					"name" to fmt("{}-card", ctx["name"]),
				),
				"data" to obj(
					"crate" to "widget-kit-inline",
					"line" to "v1",
					"color" to p("color"),
				),
			)),
		),
	),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to obj(
			"apiVersion" to "kitinline.example.com/v1alpha1",
			"kind" to "Widget",
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"spec" to obj(
				"apiLine" to "v1",
				"classRef" to "widget-kit-inline-v1-standard",
				"color" to p("color"),
				"replicas" to p("replicas"),
			),
		),
	),
)
