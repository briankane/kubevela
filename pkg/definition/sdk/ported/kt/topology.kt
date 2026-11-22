// topology, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** topology publishes topology. */
fun topology(): String = define(
	kind = "policy",
	name = "topology",
	spec = obj(
		"description" to "Describe the destination where components should be deployed to.",
		"params" to decl(obj(
			"clusters" to t.list(t.string()).describe("Specify the names of the clusters to select.").optional(),
			"clusterLabelSelector" to t.cue("""{
	[string]: string
}""").describe("Specify the label selector for clusters").optional(),
			"allowEmpty" to t.bool().describe("Ignore empty cluster error").optional(),
			"clusterSelector" to t.cue("""{
	[string]: string
}""").describe("Deprecated: Use clusterLabelSelector instead.").optional(),
			"namespace" to t.string().describe("Specify the target namespace to deploy in the selected clusters, default inherit the original namespace.").optional(),
		)),
	),
)
