// widget, decompiled by structured.DecompileCrate.
package cratebrokenimportsinline103widgetkit

import io.kubevela.definitions.*

/** v1Widget publishes widget. */
fun v1Widget(): String = defineComponent(
	name = "widget",
	description = "",
	alias = "",
	params = decl(obj(
	)),
	workload = obj(
		"definition" to configMap(obj()),
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(),
		)),
	),
)
