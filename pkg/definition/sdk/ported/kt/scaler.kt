// scaler, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** scaler publishes scaler. */
fun scaler(): String = defineTrait(
	name = "scaler",
	description = "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"replicas" to t.int().describe("Specify the number of workload").default(1),
	)),
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
	),
	patch = marked(obj(
		"spec" to obj(
			"replicas" to p("replicas"),
		),
	)).patchStrategy("retainKeys"),
)
