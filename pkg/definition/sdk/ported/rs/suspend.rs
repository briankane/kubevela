// suspend, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// suspend publishes suspend.
pub fn suspend() -> String {
	WorkflowStepDefinition {
		name: "suspend",
		imports: vec!["vela/builtin"],
		description: "Suspend the current workflow, it can be resumed by 'vela workflow resume' command.".into(),
		category: "Process Control".into(),
		params: decl(obj! {
			"duration" => t::string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
			"message" => t::string().describe("The suspend message to show").optional(),
		}).into(),
		run: obj! {
			"suspend" => all!(BUILTIN_SUSPEND, obj! {
				"$params" => obj! {
					If(p("duration").is_set()) => obj! {
						"duration" => p("duration"),
					},
					If(p("message").is_set()) => obj! {
						"message" => p("message"),
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
