// list-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// list_config publishes list-config.
pub fn list_config() -> String {
	WorkflowStepDefinition {
		name: "list-config",
		imports: vec!["vela/config"],
		helpers: Some(obj! {
			// A default read from the context is not concrete when the schema is
			// published, so required keeps the parameter listed as required there.
			"#ConfigNamespace" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue("string"),
				"default" => ctx().get("namespace"),
				"required" => true,
				"description" => "Specify the namespace of the config.",
			}),
			Let("ConfigStep") => all!(cue("definition.#WorkflowStep"), obj! {
				"category" => "Config Management",
			}),
		}.into_value()),
		with: vec![cue("ConfigStep").into_value()],
		description: "List the configs of a template, Config-backed and legacy, each once".into(),
		params: decl(obj! {
			"template" => t::string().describe("Specify the template of the config."),
			"namespace" => raw_param("#ConfigNamespace"),
		}).into(),
		run: obj! {
			"output" => call(CONFIG_LIST_CONFIG, ConfigListConfigParams {
				template: p("template").into(),
				namespace: p("namespace").into(),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
