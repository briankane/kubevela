// print-message-in-status, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** printMessageInStatus publishes print-message-in-status. */
fun printMessageInStatus(): String = define(
	kind = "workflow-step",
	name = "print-message-in-status",
	imports = listOf("vela/builtin"),
	spec = obj(
		"description" to "print message in workflow step status",
		"category" to "Process Control",
		"params" to decl(obj(
			"message" to t.string(),
		)),
		"run" to obj(
			"msg" to call(BuiltinMessage, BuiltinMessageParams(
				message = p("message"),
			)),
		),
	),
)
