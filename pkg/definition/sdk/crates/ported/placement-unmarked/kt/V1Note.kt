// note, decompiled by structured.DecompileCrate.
package crateplacementunmarked

import io.kubevela.definitions.*

/** v1Note publishes note. */
fun v1Note(): String = defineComponent(
	name = "note",
	description = "",
	params = decl(obj(
		"message" to paramOf(oneOf("v1", stringType)).default("v1"),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"note" to p("message"),
			),
		)),
	),
)
