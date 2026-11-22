// print-message-in-status, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// print_message_in_status publishes print-message-in-status.
pub fn print_message_in_status() -> String {
	Def {
		kind: "workflow-step",
		name: "print-message-in-status",
		imports: vec!["vela/builtin"],
		spec: obj! {
			"description" => "print message in workflow step status",
			"category" => "Process Control",
			"params" => decl(obj! {
				"message" => t::string(),
			}),
			"run" => obj! {
				"msg" => call(BUILTIN_MESSAGE, BuiltinMessageParams {
					message: p("message").into(),
					..Default::default()
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
