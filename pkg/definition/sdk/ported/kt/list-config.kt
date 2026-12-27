// list-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val configNamespace = def("ConfigNamespace")
private val configStep = local("ConfigStep")

/** listConfig publishes list-config. */
fun listConfig(): String = defineWorkflowStep(
	name = "list-config",
	imports = listOf("vela/config"),
	helpers = obj(
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		configNamespace to parameterSchema.with(obj(
			"type" to stringType,
			"default" to ctx["namespace"],
			"required" to true,
			"description" to "Specify the namespace of the config.",
		)),
		Let("ConfigStep") to workflowStepSchema.with(obj(
			"category" to "Config Management",
		)),
	),
	with = listOf(configStep),
	description = "List the configs of a template, Config-backed and legacy, each once",
	params = decl(obj(
		"template" to t.string().describe("Specify the template of the config."),
		"namespace" to configNamespace,
	)),
	idempotent = true,
	run = obj(
		"output" to call(ConfigListConfig, ConfigListConfigParams(
			template = p("template"),
			namespace = p("namespace"),
		)),
	),
)
