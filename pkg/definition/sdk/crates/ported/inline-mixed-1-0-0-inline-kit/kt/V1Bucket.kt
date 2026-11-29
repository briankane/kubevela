// bucket, decompiled by structured.DecompileCrate.
package crateinlinemixed100inlinekit

import io.kubevela.definitions.*

/** v1Bucket publishes bucket. */
fun v1Bucket(): String = defineComponent(
	name = "bucket",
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
			"data" to obj(
				"origin" to "inline-kit",
			),
		)),
	),
)
