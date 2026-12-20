// note, decompiled by structured.DecompileCrate.
package cratedollardata

import io.kubevela.definitions.*

/** v1Note publishes note. */
fun v1Note(): String = defineComponent(
	name = "note",
	description = "A note.",
	params = decl(obj(
		"text" to paramOf(oneOf("\$HOME", stringType)).default("\$HOME"),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"text" to p("text"),
			),
		)),
	),
)
