// share-cloud-resource, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val envBindingParams = def("EnvBindingParams")
private val thisApp = def("ThisApp")
private val cloudResourceStep = local("CloudResourceStep")

/** shareCloudResource publishes share-cloud-resource. */
fun shareCloudResource(): String = defineWorkflowStep(
	name = "share-cloud-resource",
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
	description = "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.",
	params = decl(obj(
		"placements" to paramOf(listType(obj(
			optional("namespace") to stringType,
			optional("cluster") to stringType,
		))).describe("Declare the location to bind"),
	)),
	idempotent = true,
	run = obj(
		"app" to OpShareCloudResource.with(thisApp, obj(
			"env" to p("env"),
			"policy" to p("policy"),
			"placements" to p("placements"),
		)),
	),
)
