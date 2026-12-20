// apply-component, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val deliveryStep = local("DeliveryStep")

/** applyComponent publishes apply-component. */
fun applyComponent(): String = defineWorkflowStep(
	name = "apply-component",
	helpers = obj(
		// A step delivering the Application's own components.
		Let("DeliveryStep") to workflowStepSchema.with(obj(
			"category" to "Application Delivery",
			"scope" to "Application",
		)),
	),
	with = listOf(deliveryStep),
	description = "Apply a specific component and its corresponding traits in application",
	params = decl(obj(
		"component" to t.string().describe("Specify the component name to apply"),
		"cluster" to t.string().describe("Specify the cluster").default(""),
		"namespace" to t.string().describe("Specify the namespace").default(""),
	)),
)
