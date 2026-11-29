// labeler, decompiled by structured.DecompileCrate.
package crategadgetkit100

import io.kubevela.definitions.*

/** v1Labeler publishes labeler. */
fun v1Labeler(): String = defineTrait(
	name = "labeler",
	description = "Adds gadget-kit labels to the component's workload.",
	alias = "",
	params = decl(obj(
	)),
	podDisruptive = false,
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"kit.example.com/labeled-by" to "gadget-kit-v1-labeler",
			),
		),
	),
)
