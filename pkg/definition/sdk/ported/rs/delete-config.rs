// delete-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// delete_config publishes delete-config.
pub fn delete_config() -> String {
	WorkflowStepDefinition {
		name: "delete-config",
		imports: vec!["vela/config"],
		helpers: Some(obj! {
			"#ConfigName" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue("string"),
				"required" => true,
				"description" => "Specify the name of the config.",
			}),
			// A default read from the context is not concrete when the schema is
			// published, so required keeps the parameter listed as required there.
			"#ConfigNamespace" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue("string"),
				"default" => ctx().get("namespace"),
				"required" => true,
				"description" => "Specify the namespace of the config.",
			}),
			// The parameters naming one config.
			"#ConfigParams" => all!(cue("definition.#Params"), obj! {
				"name" => cue("#ConfigName"),
				"namespace" => cue("#ConfigNamespace"),
			}),
			// The $params naming one config, from a step's params.
			"#ConfigRef" => cue(r#"{
	#params:   _
	name:      #params.name.value
	namespace: #params.namespace.value
	...
}"#),
			Let("ConfigStep") => all!(cue("definition.#WorkflowStep"), obj! {
				"category" => "Config Management",
			}),
		}.into_value()),
		with: vec![cue("ConfigStep").into_value()],
		description: "Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs".into(),
		params: cue("#ConfigParams").into(),
		run: obj! {
			"deploy" => all!(cue("config.#DeleteConfig"), obj! {
				"$params" => all!(cue("#ConfigRef"), obj! {
					"#params" => cue("params"),
				}),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
