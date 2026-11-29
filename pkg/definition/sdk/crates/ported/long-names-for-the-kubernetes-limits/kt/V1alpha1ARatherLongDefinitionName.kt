// a-rather-long-definition-name, decompiled by structured.DecompileCrate.
package cratelongnamesforthekuberneteslimits

import io.kubevela.definitions.*

/** v1alpha1ARatherLongDefinitionName publishes a-rather-long-definition-name. */
fun v1alpha1ARatherLongDefinitionName(): String = defineComponent(
	name = "a-rather-long-definition-name",
	description = "Installed as a name of 76 characters.",
	params = decl(obj(
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"ok" to "yes",
			),
		)),
	),
)
