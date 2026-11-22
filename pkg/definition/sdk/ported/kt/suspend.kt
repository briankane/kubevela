// suspend, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** suspend publishes suspend. */
fun suspend(): String = define(
	kind = "workflow-step",
	name = "suspend",
	imports = listOf("vela/builtin"),
	spec = obj(
		"description" to "Suspend the current workflow, it can be resumed by 'vela workflow resume' command.",
		"category" to "Process Control",
		"params" to decl(obj(
			"duration" to t.string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
			"message" to t.string().describe("The suspend message to show").optional(),
		)),
		"run" to obj(
			"suspend" to all(cue("builtin.#Suspend"), obj(
				"\$params" to obj(
					If(p("duration").isSet()) to obj(
						"duration" to p("duration"),
					),
					If(p("message").isSet()) to obj(
						"message" to p("message"),
					),
				),
			)),
		),
	),
)
