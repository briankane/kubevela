// scaler, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** scaler publishes scaler. */
fun scaler(): String = define(
	kind = "trait",
	name = "scaler",
	spec = obj(
		"description" to "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		"podDisruptive" to false,
		"appliesTo" to arr(
			"deployments.apps",
			"statefulsets.apps",
		),
		"params" to decl(obj(
			"replicas" to t.int().describe("Specify the number of workload").default(1),
		)),
		Doc("patch") to "+patchStrategy=retainKeys",
		"patch" to obj(
			"spec" to obj(
				"replicas" to p("replicas"),
			),
		),
	),
)
