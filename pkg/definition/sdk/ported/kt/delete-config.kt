// delete-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** deleteConfig publishes delete-config. */
fun deleteConfig(): String = defineWorkflowStep(
	name = "delete-config",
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
	description = "Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs",
	params = cue("#ConfigParams"),
	run = obj(
		"deploy" to all(cue("config.#DeleteConfig"), obj(
			"\$params" to all(cue("#ConfigRef"), obj(
				"#params" to cue("params"),
			)),
		)),
	),
)
