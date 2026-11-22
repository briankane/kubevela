// step-group, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// step_group publishes step-group.
pub fn step_group() -> String {
	Def {
		kind: "workflow-step",
		name: "step-group",
		spec: obj! {
			"description" => "A special step that you can declare 'subSteps' in it, 'subSteps' is an array containing any step type whose valid parameters do not include the `step-group` step type itself. The sub steps were executed in parallel.",
			"category" => "Process Control",
			"params" => decl(obj! {
			}),
			// The engine runs the sub steps; nop keeps the template from being empty, which is invalid.
			"run" => obj! {
				"nop" => obj! {},
			},
		},
		..Default::default()
	}
	.publish()
}
