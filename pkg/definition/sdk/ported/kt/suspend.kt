// suspend, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** suspend publishes suspend. */
fun suspend(): String = defineWorkflowStep(
	name = "suspend",
	imports = listOf("vela/builtin"),
	description = "Suspend the current workflow, it can be resumed by 'vela workflow resume' command.",
	params = decl(obj(
		"duration" to t.string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
		"message" to t.string().describe("The suspend message to show").optional(),
	)),
	category = "Process Control",
	idempotent = true,
	run = obj(
		"suspend" to BuiltinSuspend.callWith(obj(
			If(p("duration").isSet()) to obj(
				"duration" to p("duration"),
			),
			If(p("message").isSet()) to obj(
				"message" to p("message"),
			),
		)),
	),
)
