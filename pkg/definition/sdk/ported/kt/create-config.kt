// create-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** createConfig publishes create-config. */
fun createConfig(): String = define(
	kind = "workflow-step",
	name = "create-config",
	imports = listOf("vela/config"),
	helpers = obj(
		"#ConfigName" to all(cue("definition.#Parameter"), obj(
			"type" to cue("string"),
			"required" to true,
			"description" to "Specify the name of the config.",
		)),
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		"#ConfigNamespace" to all(cue("definition.#Parameter"), obj(
			"type" to cue("string"),
			"default" to ctx["namespace"],
			"required" to true,
			"description" to "Specify the namespace of the config.",
		)),
		// The parameters naming one config.
		"#ConfigParams" to all(cue("definition.#Params"), obj(
			"name" to cue("#ConfigName"),
			"namespace" to cue("#ConfigNamespace"),
		)),
		// The $params naming one config, from a step's params.
		"#ConfigRef" to cue("""{
	#params:   _
	name:      #params.name.value
	namespace: #params.namespace.value
	...
}"""),
		Let("ConfigStep") to all(cue("definition.#WorkflowStep"), obj(
			"category" to "Config Management",
		)),
	),
	spec = all(cue("ConfigStep"), obj(
		"description" to "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
		"params" to all(cue("#ConfigParams"), obj(
			"template" to obj(
				"type" to cue("string"),
				"description" to "Specify the template of the config.",
			),
			"config" to obj(
				"type" to cue("{...}"),
				"required" to true,
				"description" to "Specify the content of the config.",
			),
		)),
		"run" to obj(
			"deploy" to all(cue("config.#CreateConfig"), obj(
				"\$params" to all(cue("#ConfigRef"), obj(
					"#params" to cue("params"),
					If(p("template").isSet()) to obj(
						"template" to p("template"),
					),
					"config" to p("config"),
				)),
			)),
		),
	)),
)
