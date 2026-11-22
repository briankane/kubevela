// share-cloud-resource, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** shareCloudResource publishes share-cloud-resource. */
fun shareCloudResource(): String = define(
	kind = "workflow-step",
	name = "share-cloud-resource",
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
	spec = all(cue("CloudResourceStep"), obj(
		"description" to "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.",
		"params" to decl(obj(
			"placements" to t.cue("""[...{
	namespace?: string
	cluster?:   string
}]""").describe("Declare the location to bind"),
		)),
		"run" to obj(
			"app" to all(cue("op.#ShareCloudResource"), cue("#ThisApp"), obj(
				"env" to p("env"),
				"policy" to p("policy"),
				"placements" to p("placements"),
			)),
		),
	)),
)
