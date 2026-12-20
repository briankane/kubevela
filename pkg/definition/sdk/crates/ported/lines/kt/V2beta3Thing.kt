// thing, decompiled by structured.DecompileCrate.
package cratelines

import io.kubevela.definitions.*

/** v2beta3Thing publishes thing. */
fun v2beta3Thing(): String = defineComponent(
	name = "thing",
	description = "The v2beta3 thing.",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"line" to "v2beta3",
			),
		)),
	),
)
