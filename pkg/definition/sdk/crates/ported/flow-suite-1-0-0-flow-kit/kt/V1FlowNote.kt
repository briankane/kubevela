// flow-note, decompiled by structured.DecompileCrate.
package crateflowsuite100flowkit

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

/** v1FlowNote publishes flow-note. */
fun v1FlowNote(): String = defineWorkflowStep(
	name = "flow-note",
	imports = listOf("vela/kube"),
	description = "Applies a ConfigMap in the Application's namespace holding the given data.",
	params = decl(obj(
		"name" to t.string().describe("Name of the ConfigMap to apply"),
		"data" to paramOf(mapType(stringType)).describe("Data the ConfigMap holds"),
	)),
	run = obj(
		"apply" to call(KubeApply.of(::ConfigMapRef), KubeApplyParamsOf<ConfigMap>(
			value = As<ConfigMap>(configMap(obj(
				"metadata" to obj(
					"name" to p("name"),
					"namespace" to ctx["namespace"],
				),
				"data" to p("data"),
			))),
		)),
	),
)
