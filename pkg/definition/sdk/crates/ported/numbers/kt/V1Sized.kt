// sized, decompiled by structured.DecompileCrate.
package cratenumbers

import io.kubevela.definitions.*

/** v1Sized publishes sized. */
fun v1Sized(): String = defineComponent(
	name = "sized",
	description = "Defaults past what a float holds.",
	params = decl(obj(
		"big" to paramOf(oneOf(9007199254740993L, intType)).default(9007199254740993L),
		"neg" to t.int().default(-7),
		"frac" to paramOf(oneOf(0.25, floatType)).default(0.25),
		"min" to paramOf(intType.min(Long.MIN_VALUE)),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"big" to fmt("{}", p("big")),
				"neg" to fmt("{}", p("neg")),
				"frac" to fmt("{}", p("frac")),
			),
		)),
	),
)
