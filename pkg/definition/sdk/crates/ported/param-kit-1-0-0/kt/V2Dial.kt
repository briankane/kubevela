// dial, decompiled by structured.DecompileCrate.
package crateparamkit100

import io.kubevela.definitions.*

/** v2Dial publishes dial. */
fun v2Dial(): String = defineComponent(
	name = "dial",
	description = "",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"line" to "v2",
			),
		)),
	),
)
