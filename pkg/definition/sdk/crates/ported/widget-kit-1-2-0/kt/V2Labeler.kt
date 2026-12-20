// labeler, decompiled by structured.DecompileCrate.
package cratewidgetkit120

import io.kubevela.definitions.*

/** v2Labeler publishes labeler. */
fun v2Labeler(): String = defineTrait(
	name = "labeler",
	description = "widget-kit v2 labeler: tier label plus a line label.",
	params = decl(obj(
		"tier" to paramOf(oneOf("silver", stringType)).default("silver"),
	)),
	podDisruptive = false,
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"kit.example.com/tier" to p("tier"),
				"kit.example.com/line" to "v2",
				"kit.example.com/labeled-by" to "widget-kit-v2-labeler",
			),
		),
	),
)
