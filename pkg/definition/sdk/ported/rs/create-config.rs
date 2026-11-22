// create-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// create_config publishes create-config.
pub fn create_config() -> String {
	let configName = def("ConfigName");
	let configNamespace = def("ConfigNamespace");
	let configParams = def("ConfigParams");
	let configRef = def("ConfigRef");
	let params = def("params");
	let configStep = local("ConfigStep");
	let params_ = local("params");
	WorkflowStepDefinition {
		name: "create-config",
		imports: vec!["vela/config"],
		helpers: Some(obj! {
			configName => parameter_schema().with(obj! {
				"type" => string_type(),
				"required" => true,
				"description" => "Specify the name of the config.",
			}),
			// A default read from the context is not concrete when the schema is
			// published, so required keeps the parameter listed as required there.
			configNamespace => parameter_schema().with(obj! {
				"type" => string_type(),
				"default" => ctx().get("namespace"),
				"required" => true,
				"description" => "Specify the namespace of the config.",
			}),
			// The parameters naming one config.
			configParams => params_schema().with(obj! {
				"name" => configName.clone(),
				"namespace" => configNamespace.clone(),
			}),
			// The $params naming one config, from a step's params.
			configRef => open(obj! {
				params => any_type(),
				"name" => params.get(["name", "value"]),
				"namespace" => params.get(["namespace", "value"]),
			}),
			Let("ConfigStep") => workflow_step_schema().with(obj! {
				"category" => "Config Management",
			}),
		}.into_value()),
		with: vec![configStep.clone().into_value()],
		description: "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)".into(),
		params: configParams.clone().with(obj! {
			"template" => obj! {
				"type" => string_type(),
				"description" => "Specify the template of the config.",
			},
			"config" => obj! {
				"type" => object_type(),
				"required" => true,
				"description" => "Specify the content of the config.",
			},
		}).into(),
		run: obj! {
			"deploy" => all!(CONFIG_CREATE_CONFIG, obj! {
				"$params" => configRef.clone().with(obj! {
					params => params_.clone(),
					If(p("template").is_set()) => obj! {
						"template" => p("template"),
					},
					"config" => p("config"),
				}),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
