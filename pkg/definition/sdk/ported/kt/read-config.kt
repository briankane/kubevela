// read-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** readConfig publishes read-config. */
fun readConfig(): String = defineWorkflowStep(
	name = "read-config",
	imports = listOf("vela/config"),
	helpers = obj(
		"#ConfigName" to all(parameterSchema, obj(
			"type" to stringType,
			"required" to true,
			"description" to "Specify the name of the config.",
		)),
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		"#ConfigNamespace" to all(parameterSchema, obj(
			"type" to stringType,
			"default" to ctx["namespace"],
			"required" to true,
			"description" to "Specify the namespace of the config.",
		)),
		// The parameters naming one config.
		"#ConfigParams" to all(paramsSchema, obj(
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
		Let("ConfigStep") to all(workflowStepSchema, obj(
			"category" to "Config Management",
		)),
	),
	with = listOf(cue("ConfigStep")),
	description = "Read a config, whichever holds it: a Config's Secret or a legacy one",
	params = cue("#ConfigParams"),
	run = obj(
		"output" to all(cue("config.#ReadConfig"), obj(
			"\$params" to all(cue("#ConfigRef"), obj(
				"#params" to cue("params"),
			)),
		)),
	),
)
