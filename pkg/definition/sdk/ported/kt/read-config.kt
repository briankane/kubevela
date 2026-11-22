// read-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** readConfig publishes read-config. */
fun readConfig(): String = define(
	kind = "workflow-step",
	name = "read-config",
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
		"description" to "Read a config, whichever holds it: a Config's Secret or a legacy one",
		"params" to cue("#ConfigParams"),
		"run" to obj(
			"output" to all(cue("config.#ReadConfig"), obj(
				"\$params" to all(cue("#ConfigRef"), obj(
					"#params" to cue("params"),
				)),
			)),
		),
	)),
)
