// when, decompiled by structured.DecompileCrate.
package cratekeywords

import io.kubevela.definitions.*

/** v1When publishes when. */
fun v1When(): String = defineTrait(
	name = "when",
	description = "A trait named when.",
	params = decl(obj(
		"return" to paramOf(oneOf("r", stringType)).default("r"),
	)),
	appliesTo = arr(
		"*",
	),
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"keywords/when" to p("return"),
			),
		),
	),
)
