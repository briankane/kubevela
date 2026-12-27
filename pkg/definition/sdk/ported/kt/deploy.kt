// deploy, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val deliveryStep = local("DeliveryStep")

/** deploy publishes deploy. */
fun deploy(): String = defineWorkflowStep(
	name = "deploy",
	imports = listOf("vela/builtin", "vela/multicluster"),
	helpers = obj(
		// A step delivering the Application's own components.
		Let("DeliveryStep") to workflowStepSchema.with(obj(
			"category" to "Application Delivery",
			"scope" to "Application",
		)),
	),
	with = listOf(deliveryStep),
	description = "A powerful and unified deploy step for components multi-cluster delivery with policies.",
	params = decl(obj(
		"auto" to t.bool().describe("If set to false, the workflow will suspend automatically before this step, default to be true.").default(true),
		"policies" to t.list(t.string()).describe("Declare the policies that used for this deployment. If not specified, the components will be deployed to the hub cluster.").defaultFrom(arr()),
		"parallelism" to t.int().describe("Maximum number of concurrent delivered components.").default(5),
		"ignoreTerraformComponent" to t.bool().describe("If set false, this step will apply the components with the terraform workload.").default(true),
	)),
	idempotent = true,
	run = obj(
		If(eq(p("auto"), false)) to obj(
			"suspend" to call(BuiltinSuspend, BuiltinSuspendParams(
				message = As<String>(fmt("Waiting approval to the deploy step \"{}\"", ctx["stepName"])),
			)),
		),
		"deploy" to call(MulticlusterDeploy, MulticlusterDeployParams(
			policies = p("policies"),
			parallelism = p("parallelism"),
			ignoreTerraformComponent = p("ignoreTerraformComponent"),
		)),
	),
)
