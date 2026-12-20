// preview, decompiled by structured.DecompileCrate.
package cratedemostore110

import io.kubevela.definitions.*

/** v1alpha1Preview publishes preview. */
fun v1alpha1Preview(): String = defineComponent(
	name = "preview",
	description = "Experimental capability, shipped but not installed.",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"renderedBy" to "demo-store-v1alpha1-preview",
			),
		)),
	),
)
