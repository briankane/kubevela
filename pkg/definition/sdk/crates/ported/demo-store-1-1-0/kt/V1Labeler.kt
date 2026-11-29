// labeler, decompiled by structured.DecompileCrate.
package cratedemostore110

import io.kubevela.definitions.*

/** v1Labeler publishes labeler. */
fun v1Labeler(): String = defineTrait(
	name = "labeler",
	description = "Adds labels to the component's rendered workload.",
	params = decl(obj(
		"labels" to paramOf(mapType(stringType)).describe("Labels merged onto the workload's metadata."),
	)),
	podDisruptive = false,
	appliesTo = arr(
		"*",
	),
	// A trait template uses "patch" to modify the component's output
	// in place, rather than "output" to render a new resource.
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				spread(objForKV(p("labels"), { key_, label -> obj(
						key(key_) to label,
					) })),
			),
		),
	),
)
