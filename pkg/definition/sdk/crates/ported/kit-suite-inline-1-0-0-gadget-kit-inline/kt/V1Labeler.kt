// labeler, decompiled by structured.DecompileCrate.
package cratekitsuiteinline100gadgetkitinline

import io.kubevela.definitions.*

/** v1Labeler publishes labeler. */
fun v1Labeler(): String = defineTrait(
	name = "labeler",
	description = "Adds gadget-kit-inline labels to the component's workload.",
	alias = "",
	params = decl(obj(
	)),
	podDisruptive = false,
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"kitinline.example.com/labeled-by" to "gadget-kit-inline-v1-labeler",
			),
		),
	),
)
