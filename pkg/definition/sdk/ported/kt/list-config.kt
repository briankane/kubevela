// list-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** listConfig publishes list-config. */
fun listConfig(): String = define(
	kind = "workflow-step",
	name = "list-config",
	imports = listOf("vela/config"),
	helpers = obj(
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		"#ConfigNamespace" to all(cue("definition.#Parameter"), obj(
			"type" to cue("string"),
			"default" to ctx["namespace"],
			"required" to true,
			"description" to "Specify the namespace of the config.",
		)),
		Let("ConfigStep") to all(cue("definition.#WorkflowStep"), obj(
			"category" to "Config Management",
		)),
	),
	spec = all(cue("ConfigStep"), obj(
		"description" to "List the configs of a template, Config-backed and legacy, each once",
		"params" to decl(obj(
			"template" to t.string().describe("Specify the template of the config."),
			"namespace" to rawParam("#ConfigNamespace"),
		)),
		"run" to obj(
			"output" to call(ConfigListConfig, ConfigListConfigParams(
				template = p("template"),
				namespace = p("namespace"),
			)),
		),
	)),
)
