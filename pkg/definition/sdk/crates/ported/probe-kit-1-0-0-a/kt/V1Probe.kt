// probe, decompiled by structured.DecompileCrate.
package crateprobekit100a

import io.kubevela.definitions.*

/** v1Probe publishes probe. */
fun v1Probe(): String = defineComponent(
	name = "probe",
	description = "probe-kit v1 probe (build a).",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"build" to "a",
			),
		)),
	),
)
