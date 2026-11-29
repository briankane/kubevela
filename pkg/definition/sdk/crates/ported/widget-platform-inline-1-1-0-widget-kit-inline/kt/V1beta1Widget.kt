// widget, decompiled by structured.DecompileCrate.
package cratewidgetplatforminline110widgetkitinline

import io.kubevela.definitions.*

/** v1beta1Widget publishes widget. */
fun v1beta1Widget(): String = defineComponent(
	name = "widget",
	description = "widget-kit-inline v1beta1 preview Widget (line disabled).",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"line" to "v1beta1",
			),
		)),
	),
)
