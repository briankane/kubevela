// note, decompiled by structured.DecompileCrate.
package crateplacementinline100placedkit

import io.kubevela.definitions.*

/** v1Note publishes note. */
fun v1Note(): String = defineComponent(
	name = "note",
	description = "",
	alias = "",
	params = decl(obj(
	)),
	workload = obj(
		"definition" to configMap(obj()),
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(),
		)),
	),
)
