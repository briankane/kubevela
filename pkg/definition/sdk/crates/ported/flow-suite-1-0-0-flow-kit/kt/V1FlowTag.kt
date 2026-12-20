// flow-tag, decompiled by structured.DecompileCrate.
package crateflowsuite100flowkit

import io.kubevela.definitions.*

/** v1FlowTag publishes flow-tag. */
fun v1FlowTag(): String = definePolicy(
	name = "flow-tag",
	description = "Labels the Application with who tagged it.",
	params = decl(obj(
		"by" to t.string().describe("Value of the flow.example.com/tagged-by label"),
	)),
	scope = "Application",
	output = obj(
		"labels" to obj(
			"flow.example.com/tagged-by" to p("by"),
		),
	),
)
