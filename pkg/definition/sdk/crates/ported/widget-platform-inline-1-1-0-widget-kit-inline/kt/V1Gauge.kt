// gauge, decompiled by structured.DecompileCrate.
package cratewidgetplatforminline110widgetkitinline

import io.kubevela.definitions.*

/** v1Gauge publishes gauge. */
fun v1Gauge(): String = defineComponent(
	name = "gauge",
	description = "widget-kit-inline v1 Gauge (added in crate 1.1.0).",
	alias = "",
	params = decl(obj(
		"reading" to paramOf(oneOf(50, intType.min(0).max(100))).describe("Gauge reading").default(50),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"crate" to "widget-kit-inline",
				"line" to "v1",
				"reading" to fmt("{}", p("reading")),
				"since" to "1.1.0",
			),
		)),
	),
)
