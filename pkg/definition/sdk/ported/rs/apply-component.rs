// apply-component, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// apply_component publishes apply-component.
pub fn apply_component() -> String {
	let deliveryStep = local("DeliveryStep");
	WorkflowStepDefinition {
		name: "apply-component",
		helpers: Some(obj! {
			// A step delivering the Application's own components.
			Let("DeliveryStep") => workflow_step_schema().with(obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
			}),
		}.into_value()),
		with: vec![deliveryStep.clone().into_value()],
		description: "Apply a specific component and its corresponding traits in application".into(),
		params: decl(obj! {
			"component" => t::string().describe("Specify the component name to apply"),
			"environment" => t::string().describe("The project's environment to use, in place of a namespace").optional(),
			"cluster" => t::string().describe("Specify the cluster").default(""),
			"namespace" => t::string().describe("Specify the namespace").default(""),
		}).into(),
		idempotent: true.into(),
		..Default::default()
	}
	.publish()
}
