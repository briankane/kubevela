// meter, decompiled by structured.DecompileCrate.
package crateparamkit100

import io.kubevela.definitions.*

/** v1Meter publishes meter. */
fun v1Meter(): String = defineComponent(
	name = "meter",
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
				"line" to "v1",
			),
		)),
	),
)
