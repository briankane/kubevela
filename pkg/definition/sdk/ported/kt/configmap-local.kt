// configmap-local, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

/** configmapLocal publishes configmap-local. */
fun configmapLocal(): String = define(
	kind = "source",
	name = "configmap-local",
	imports = listOf("vela/kube"),
	spec = obj(
		"description" to "Reads a ConfigMap's data from the Application's own namespace on the cluster being rendered for. Values are strings, as Kubernetes stores them.",
		"schema" to obj(
			"data" to cue("""{
	[string]: string
}"""),
		),
		"storage" to obj(
			"storageTTL" to "5m",
			"onStaleFailure" to "use-stale",
		),
		"params" to decl(obj(
			"name" to t.string().describe("Name of the ConfigMap, read from the Application's own namespace"),
		)),
		"run" to obj(
			"_cm" to call(KubeGet, KubeGetParams(
				cluster = ctx["cluster"],
				resource = KubeGetParamsResource(
					apiVersion = v<String>("v1"),
					kind = v<String>("ConfigMap"),
					metadata = KubeGetParamsResourceMetadata(
						name = p("name"),
						namespace = ctx["namespace"],
					),
				),
			)),
			"output" to obj(
				"data" to cue("_cm.\$returns.data"),
			),
		),
	),
)
