// note, decompiled by structured.DecompileCrate.
package cratewidgetplatforminline110widgetkitinline

import io.kubevela.definitions.*

/** v1Note publishes note. */
fun v1Note(): String = defineTrait(
	name = "note",
	description = "Writes a ConfigMap note next to the component.",
	params = decl(obj(
		"text" to paramOf(oneOf("noted by widget-kit-inline v1", stringType)).describe("Text stored in the note").default("noted by widget-kit-inline v1"),
	)),
	outputs = obj(
		"note" to obj(
			"resource" to configMap(obj(
				"metadata" to obj(
					"name" to fmt("{}-note", ctx["name"]),
				),
				"data" to obj(
					"text" to p("text"),
				),
			)),
		),
	),
	podDisruptive = false,
)
