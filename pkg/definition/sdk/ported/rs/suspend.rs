// suspend, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// suspend publishes suspend.
pub fn suspend() -> String {
	Def {
		kind: "workflow-step",
		name: "suspend",
		imports: vec!["vela/builtin"],
		spec: obj! {
			"description" => "Suspend the current workflow, it can be resumed by 'vela workflow resume' command.",
			"category" => "Process Control",
			"params" => decl(obj! {
				"duration" => t::string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
				"message" => t::string().describe("The suspend message to show").optional(),
			}),
			"run" => obj! {
				"suspend" => all!(cue("builtin.#Suspend"), obj! {
					"$params" => obj! {
						If(p("duration").is_set()) => obj! {
							"duration" => p("duration"),
						},
						If(p("message").is_set()) => obj! {
							"message" => p("message"),
						},
					},
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
