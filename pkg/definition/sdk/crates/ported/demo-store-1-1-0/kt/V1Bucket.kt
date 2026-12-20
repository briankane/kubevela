// bucket, decompiled by structured.DecompileCrate.
package cratedemostore110

import io.kubevela.definitions.*

/** v1Bucket publishes bucket. */
fun v1Bucket(): String = defineComponent(
	name = "bucket",
	description = "v1 of the bucket capability: renders a ConfigMap standing in for a storage bucket.",
	params = decl(obj(
		"bucketName" to t.string().describe("Name recorded for the bucket. Required, no default."),
		"tier" to t.enum("standard", "premium").describe("Optional tier label. The \"*\" marks the default.").default("standard"),
	)),
	outputs = obj(
		"marker" to obj(
			"resource" to configMap(obj(
				"metadata" to obj(
					"name" to add(ctx["name"], "-marker"),
				),
				"data" to obj(
					"line" to "v1",
				),
			)),
		),
	),
	// output is the single main resource the component renders.
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"bucket" to p("bucketName"),
				// Pinning the line into the rendered object is what makes a v1
				// vs v2 install visible in the cluster without reading labels.
				"renderedBy" to "demo-store-v1-bucket",
			),
		)),
	),
)
