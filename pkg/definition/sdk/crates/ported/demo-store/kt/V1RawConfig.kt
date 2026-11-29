// raw-config, decompiled by structured.DecompileCrate.
package cratedemostore

import io.kubevela.definitions.*

/** v1RawConfig publishes raw-config. */
fun v1RawConfig(): String = defineComponent(
	name = "raw-config",
	description = "Definition shipped as raw YAML rather than CUE.",
	alias = "",
	params = decl(obj(
		"value" to paramOf(oneOf("raw", stringType)).describe("Value written into the rendered ConfigMap.").default("raw"),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"value" to p("value"),
				"renderedBy" to "demo-store-v1-raw-config",
			),
		)),
	),
)
