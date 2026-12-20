// labeler, decompiled by structured.DecompileCrate.
package cratewidgetplatforminline120widgetkitinline

import io.kubevela.definitions.*

/** v2Labeler publishes labeler. */
fun v2Labeler(): String = defineTrait(
	name = "labeler",
	description = "widget-kit-inline v2 labeler: tier label plus a line label.",
	params = decl(obj(
		"tier" to paramOf(oneOf("silver", stringType)).default("silver"),
	)),
	podDisruptive = false,
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"kitinline.example.com/tier" to p("tier"),
				"kitinline.example.com/line" to "v2",
				"kitinline.example.com/labeled-by" to "widget-kit-inline-v2-labeler",
			),
		),
	),
)
