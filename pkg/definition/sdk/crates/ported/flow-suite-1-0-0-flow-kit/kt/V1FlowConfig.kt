// flow-config, decompiled by structured.DecompileCrate.
package crateflowsuite100flowkit

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val cm = KubeGet.hidden("cm")

/** v1FlowConfig publishes flow-config. */
fun v1FlowConfig(): String = defineSource(
	name = "flow-config",
	imports = listOf("vela/kube"),
	description = "Reads a ConfigMap's data from the Application's own namespace.",
	params = decl(obj(
		"name" to t.string().describe("Name of the ConfigMap, read from the Application's own namespace"),
	)),
	schema = obj(
		"data" to mapType(stringType),
	),
	storage = obj(
		"storageTTL" to "30s",
	),
	run = obj(
		cm to call(KubeGet, KubeGetParams(
			cluster = ctx["cluster"],
			resource = As<KubeGetParamsResource>(configMap(obj(
				"metadata" to obj(
					"name" to p("name"),
					"namespace" to ctx["namespace"],
				),
			))),
		)),
		"output" to obj(
			"data" to cm.returns().ref["data"],
		),
	),
)
