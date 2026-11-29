// labeler, decompiled by structured.DecompileCrate.
package cratewidgetkit120

import io.kubevela.definitions.*

/** v1Labeler publishes labeler. */
fun v1Labeler(): String = defineTrait(
	name = "labeler",
	description = "Adds widget-kit labels to the component's workload.",
	alias = "",
	params = decl(obj(
		"tier" to paramOf(oneOf("bronze", stringType)).describe("Value of the kit.example.com/tier label").default("bronze"),
	)),
	podDisruptive = false,
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"kit.example.com/tier" to p("tier"),
				"kit.example.com/labeled-by" to "widget-kit-v1-labeler",
			),
		),
	),
)
