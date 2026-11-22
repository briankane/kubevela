// deploy-cloud-resource, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** deployCloudResource publishes deploy-cloud-resource. */
fun deployCloudResource(): String = defineWorkflowStep(
	name = "deploy-cloud-resource",
	imports = listOf("vela/op"),
	helpers = obj(
		// The env-binding policy and env a cloud resource is delivered through.
		"#EnvBindingParams" to all(cue("definition.#Params"), obj(
			"policy" to obj(
				"type" to cue("string"),
				"default" to "",
				"description" to "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used",
			),
			"env" to obj(
				"type" to cue("string"),
				"required" to true,
				"description" to "Declare the name of the env in policy",
			),
		)),
		// The Application the step runs in.
		"#ThisApp" to cue("""{
	namespace: context.namespace
	name:      context.name
	...
}"""),
		Let("CloudResourceStep") to all(cue("definition.#WorkflowStep"), obj(
			"category" to "Application Delivery",
			"scope" to "Application",
			"params" to cue("#EnvBindingParams"),
		)),
	),
	with = listOf(cue("CloudResourceStep")),
	description = "Deploy cloud resource and deliver secret to multi clusters.",
	// Declared here so run can read it: a reference resolves lexically.
	params = cue("#EnvBindingParams"),
	run = obj(
		"app" to all(cue("op.#DeployCloudResource"), cue("#ThisApp"), obj(
			"env" to p("env"),
			"policy" to p("policy"),
		)),
	),
)
