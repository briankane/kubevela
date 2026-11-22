// replication, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** replication publishes replication. */
fun replication(): String = define(
	kind = "policy",
	name = "replication",
	spec = obj(
		"description" to "Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow.",
		"params" to decl(obj(
			"keys" to t.list(t.string()).describe("Spicify the keys of replication. Every key coresponds to a replication components"),
			"selector" to t.list(t.string()).describe("Specify the components which will be replicated.").optional(),
		)),
	),
)
