// thing, decompiled by structured.DecompileCrate.
package cratelines

import io.kubevela.definitions.*

/** v3Thing publishes thing. */
fun v3Thing(): String = defineComponent(
	name = "thing",
	description = "The v3 thing.",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"line" to "v3",
			),
		)),
	),
)
