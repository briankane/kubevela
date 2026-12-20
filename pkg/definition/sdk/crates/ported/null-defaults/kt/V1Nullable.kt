// nullable, decompiled by structured.DecompileCrate.
package cratenulldefaults

import io.kubevela.definitions.*

/** v1Nullable publishes nullable. */
fun v1Nullable(): String = defineComponent(
	name = "nullable",
	description = "Parameters defaulting to null.",
	params = decl(obj(
		"name" to paramOf(oneOf(null, stringType)).default(null),
		"limits" to paramOf(oneOf(null, objectType)).default(null),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			If(ne(p("name"), null)) to obj(
				"data" to obj(
					"name" to p("name"),
				),
			),
		)),
	),
)
