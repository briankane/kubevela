// print-message-in-status, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// print_message_in_status publishes print-message-in-status.
pub fn print_message_in_status() -> String {
	WorkflowStepDefinition {
		name: "print-message-in-status",
		imports: vec!["vela/builtin"],
		description: "print message in workflow step status".into(),
		params: decl(obj! {
			"message" => t::string(),
		}).into(),
		category: "Process Control".into(),
		idempotent: true.into(),
		run: obj! {
			"msg" => call(BUILTIN_MESSAGE, BuiltinMessageParams {
				message: p("message").into(),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
