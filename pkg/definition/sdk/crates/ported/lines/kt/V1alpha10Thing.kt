// thing, decompiled by structured.DecompileCrate.
package cratelines

import io.kubevela.definitions.*

/** v1alpha10Thing publishes thing. */
fun v1alpha10Thing(): String = defineComponent(
	name = "thing",
	description = "The v1alpha10 thing.",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"line" to "v1alpha10",
			),
		)),
	),
)
