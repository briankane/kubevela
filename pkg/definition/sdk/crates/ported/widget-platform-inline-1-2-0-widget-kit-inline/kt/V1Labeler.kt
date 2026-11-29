// labeler, decompiled by structured.DecompileCrate.
package cratewidgetplatforminline120widgetkitinline

import io.kubevela.definitions.*

/** v1Labeler publishes labeler. */
fun v1Labeler(): String = defineTrait(
	name = "labeler",
	description = "Adds widget-kit-inline labels to the component's workload.",
	alias = "",
	params = decl(obj(
		"tier" to paramOf(oneOf("bronze", stringType)).describe("Value of the kitinline.example.com/tier label").default("bronze"),
	)),
	podDisruptive = false,
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"kitinline.example.com/tier" to p("tier"),
				"kitinline.example.com/labeled-by" to "widget-kit-inline-v1-labeler",
			),
		),
	),
)
