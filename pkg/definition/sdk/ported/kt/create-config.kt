// create-config, generated from its CUE by structured.GenerateSDK.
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

/** createConfig publishes create-config. */
fun createConfig(): String = defineWorkflowStep(
	name = "create-config",
	imports = listOf("vela/config"),
	helpers = obj(
		configName to parameterSchema.with(obj(
			"type" to stringType,
			"required" to true,
			"description" to "Specify the name of the config.",
		)),
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		configNamespace to parameterSchema.with(obj(
			"type" to stringType,
			"default" to ctx["namespace"],
			"required" to true,
			"description" to "Specify the namespace of the config.",
		)),
		// The parameters naming one config.
		configParams to paramsSchema.with(obj(
			"name" to configName,
			"namespace" to configNamespace,
		)),
		// The $params naming one config, from a step's params.
		configRef to open(obj(
			params to anyType,
			"name" to params["name", "value"],
			"namespace" to params["namespace", "value"],
		)),
		Let("ConfigStep") to workflowStepSchema.with(obj(
			"category" to "Config Management",
		)),
	),
	with = listOf(configStep),
	description = "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
	params = configParams.with(obj(
		"template" to obj(
			"type" to stringType,
			"description" to "Specify the template of the config.",
		),
		"config" to obj(
			"type" to objectType,
			"required" to true,
			"description" to "Specify the content of the config.",
		),
	)),
	run = obj(
		"deploy" to all(ConfigCreateConfig, obj(
			"\$params" to configRef.with(obj(
				params to params_,
				If(p("template").isSet()) to obj(
					"template" to p("template"),
				),
				"config" to p("config"),
			)),
		)),
	),
)
