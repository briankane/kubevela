// configmap-local, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val cm = KubeGet.hidden("cm")

/** configmapLocal publishes configmap-local. */
fun configmapLocal(): String = defineSource(
	name = "configmap-local",
	imports = listOf("vela/kube"),
	description = "Reads a ConfigMap's data from the Application's own namespace on the cluster being rendered for. Values are strings, as Kubernetes stores them.",
	params = decl(obj(
		"name" to t.string().describe("Name of the ConfigMap, read from the Application's own namespace"),
	)),
	schema = obj(
		"data" to mapType(stringType),
	),
	storage = obj(
		"storageTTL" to "5m",
		"onStaleFailure" to "use-stale",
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
