// read-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val configName = def("ConfigName")
private val configNamespace = def("ConfigNamespace")
private val configParams = def("ConfigParams")
private val configRef = def("ConfigRef")
private val params = def("params")
private val configStep = local("ConfigStep")
private val params_ = local("params")

/** readConfig publishes read-config. */
fun readConfig(): String = defineWorkflowStep(
	name = "read-config",
	imports = listOf("vela/config"),
	helpers = obj(
		configName to all(parameterSchema, obj(
			"type" to stringType,
			"required" to true,
			"description" to "Specify the name of the config.",
		)),
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		configNamespace to all(parameterSchema, obj(
			"type" to stringType,
			"default" to ctx["namespace"],
			"required" to true,
			"description" to "Specify the namespace of the config.",
		)),
		// The parameters naming one config.
		configParams to all(paramsSchema, obj(
			"name" to configName,
			"namespace" to configNamespace,
		)),
		// The $params naming one config, from a step's params.
		configRef to open(obj(
			params to anyType,
			"name" to params["name", "value"],
			"namespace" to params["namespace", "value"],
		)),
		Let("ConfigStep") to all(workflowStepSchema, obj(
			"category" to "Config Management",
		)),
	),
	with = listOf(configStep),
	description = "Read a config, whichever holds it: a Config's Secret or a legacy one",
	params = configParams,
	run = obj(
		"output" to all(ConfigReadConfig, obj(
			"\$params" to all(configRef, obj(
				params to params_,
			)),
		)),
	),
)
