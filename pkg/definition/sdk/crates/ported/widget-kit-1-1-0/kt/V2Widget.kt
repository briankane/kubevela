// widget, decompiled by structured.DecompileCrate.
package cratewidgetkit110

import io.kubevela.definitions.*

/** v2Widget publishes widget. */
fun v2Widget(): String = defineComponent(
	name = "widget",
	description = "widget-kit v2 Widget (size-based, premium class).",
	alias = "",
	params = decl(obj(
		"size" to t.enum("S", "M", "L").describe("Widget size"),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to obj(
			"apiVersion" to "kit.example.com/v1alpha1",
			"kind" to "Widget",
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"spec" to obj(
				"apiLine" to "v2",
				"classRef" to "widget-kit-v2-premium",
				"size" to p("size"),
			),
		),
	),
)
