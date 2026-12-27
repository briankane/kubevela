// print-message-in-status, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** printMessageInStatus publishes print-message-in-status. */
fun printMessageInStatus(): String = defineWorkflowStep(
	name = "print-message-in-status",
	imports = listOf("vela/builtin"),
	description = "print message in workflow step status",
	params = decl(obj(
		"message" to t.string(),
	)),
	category = "Process Control",
	idempotent = true,
	run = obj(
		"msg" to call(BuiltinMessage, BuiltinMessageParams(
			message = p("message"),
		)),
	),
)
