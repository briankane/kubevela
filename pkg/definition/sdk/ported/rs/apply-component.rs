// apply-component, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// apply_component publishes apply-component.
pub fn apply_component() -> String {
	Def {
		kind: "workflow-step",
		name: "apply-component",
		helpers: Some(obj! {
			// A step delivering the Application's own components.
			Let("DeliveryStep") => all!(cue("definition.#WorkflowStep"), obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
			}),
		}),
		spec: all!(cue("DeliveryStep"), obj! {
			"description" => "Apply a specific component and its corresponding traits in application",
			"params" => decl(obj! {
				"component" => t::string().describe("Specify the component name to apply"),
				"cluster" => t::string().describe("Specify the cluster").default(""),
				"namespace" => t::string().describe("Specify the namespace").default(""),
			}),
		}),
		..Default::default()
	}
	.publish()
}
