// list-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// list_config publishes list-config.
pub fn list_config() -> String {
	let configNamespace = def("ConfigNamespace");
	let configStep = local("ConfigStep");
	WorkflowStepDefinition {
		name: "list-config",
		imports: vec!["vela/config"],
		helpers: Some(obj! {
			// A default read from the context is not concrete when the schema is
			// published, so required keeps the parameter listed as required there.
			configNamespace => parameter_schema().with(obj! {
				"type" => string_type(),
				"default" => ctx().get("namespace"),
				"required" => true,
				"description" => "Specify the namespace of the config.",
			}),
			Let("ConfigStep") => workflow_step_schema().with(obj! {
				"category" => "Config Management",
			}),
		}.into_value()),
		with: vec![configStep.clone().into_value()],
		description: "List the configs of a template, Config-backed and legacy, each once".into(),
		params: decl(obj! {
			"template" => t::string().describe("Specify the template of the config."),
			"namespace" => configNamespace.clone(),
		}).into(),
		idempotent: true.into(),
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
