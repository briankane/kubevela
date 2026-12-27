// deploy-cloud-resource, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val envBindingParams = def("EnvBindingParams")
private val thisApp = def("ThisApp")
private val cloudResourceStep = local("CloudResourceStep")

/** deployCloudResource publishes deploy-cloud-resource. */
fun deployCloudResource(): String = defineWorkflowStep(
	name = "deploy-cloud-resource",
	imports = listOf("vela/op"),
	helpers = obj(
		// The env-binding policy and env a cloud resource is delivered through.
		envBindingParams to paramsSchema.with(obj(
			"policy" to obj(
				"type" to stringType,
				"default" to "",
				"description" to "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used",
			),
			"env" to obj(
				"type" to stringType,
				"required" to true,
				"description" to "Declare the name of the env in policy",
			),
		)),
		// The Application the step runs in.
		thisApp to open(obj(
			"namespace" to ctx["namespace"],
			"name" to ctx["name"],
		)),
		Let("CloudResourceStep") to workflowStepSchema.with(obj(
			"category" to "Application Delivery",
			"scope" to "Application",
			"params" to envBindingParams,
		)),
	),
	with = listOf(cloudResourceStep),
	description = "Deploy cloud resource and deliver secret to multi clusters.",
	// Declared here so run can read it: a reference resolves lexically.
	params = envBindingParams,
	idempotent = true,
	run = obj(
		"app" to OpDeployCloudResource.with(thisApp, obj(
			"env" to p("env"),
			"policy" to p("policy"),
		)),
	),
)
