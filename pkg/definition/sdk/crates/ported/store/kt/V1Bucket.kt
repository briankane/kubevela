// bucket, decompiled by structured.DecompileCrate.
package cratestore

import io.kubevela.definitions.*

/** v1Bucket publishes bucket. */
fun v1Bucket(): String = defineComponent(
	name = "bucket",
	description = "v1 bucket. Renders a ConfigMap.",
	params = decl(obj(
		"bucketName" to t.string(),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"bucket" to p("bucketName"),
			),
		)),
	),
)
