// archive, decompiled by structured.DecompileCrate.
package cratedemostore110

import io.kubevela.definitions.*

/** v1Archive publishes archive. */
fun v1Archive(): String = defineComponent(
	name = "archive",
	description = "Cold storage capability, added in crate version 1.1.0.",
	params = decl(obj(
		"name" to t.string(),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"archive" to p("name"),
				"renderedBy" to "demo-store-v1-archive",
			),
		)),
	),
)
