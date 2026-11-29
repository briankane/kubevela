// note, decompiled by structured.DecompileCrate.
package crateplacementstore

import io.kubevela.definitions.*

/** v2Note publishes note. */
fun v2Note(): String = defineComponent(
	name = "note",
	description = "Placement e2e component.",
	params = decl(obj(
		"message" to paramOf(oneOf("v2", stringType)).default("v2"),
	)),
	workload = obj(
		"definition" to configMap(obj()),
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
