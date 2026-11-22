// create-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// create_config publishes create-config.
pub fn create_config() -> String {
	Def {
		kind: "workflow-step",
		name: "create-config",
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
		}),
		spec: all!(cue("ConfigStep"), obj! {
			"description" => "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
			"params" => all!(cue("#ConfigParams"), obj! {
				"template" => obj! {
					"type" => cue("string"),
					"description" => "Specify the template of the config.",
				},
				"config" => obj! {
					"type" => cue("{...}"),
					"required" => true,
					"description" => "Specify the content of the config.",
				},
			}),
			"run" => obj! {
				"deploy" => all!(cue("config.#CreateConfig"), obj! {
					"$params" => all!(cue("#ConfigRef"), obj! {
						"#params" => cue("params"),
						If(p("template").is_set()) => obj! {
							"template" => p("template"),
						},
						"config" => p("config"),
					}),
				}),
			},
		}),
		..Default::default()
	}
	.publish()
}
