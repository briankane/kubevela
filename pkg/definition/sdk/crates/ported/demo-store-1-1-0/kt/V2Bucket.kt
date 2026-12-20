// bucket, decompiled by structured.DecompileCrate.
package cratedemostore110

import io.kubevela.definitions.*

/** v2Bucket publishes bucket. */
fun v2Bucket(): String = defineComponent(
	name = "bucket",
	description = "v2 of the bucket capability: renames tier to class and adds a required region.",
	params = decl(obj(
		"bucketName" to t.string(),
		"region" to t.string().describe("Required in v2 and absent from v1: the breaking change this line\nexists for."),
		"class" to t.enum("standard", "premium", "archive").describe("v1's \"tier\" renamed, with a new allowed value.").default("standard"),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"bucket" to p("bucketName"),
				"region" to p("region"),
				"class" to p("class"),
				"renderedBy" to "demo-store-v2-bucket",
				// Added in 1.1.0. An upgrade rewrites this definition in place.
				"crateVersion" to "1.1.0",
			),
		)),
	),
)
