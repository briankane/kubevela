// read-config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// read_config publishes read-config.
pub fn read_config() -> String {
	let configName = def("ConfigName");
	let configNamespace = def("ConfigNamespace");
	let configParams = def("ConfigParams");
	let configRef = def("ConfigRef");
	let params = def("params");
	let configStep = local("ConfigStep");
	let params_ = local("params");
	WorkflowStepDefinition {
		name: "read-config",
		imports: vec!["vela/config"],
		helpers: Some(obj! {
			configName => all!(parameter_schema(), obj! {
				"type" => string_type(),
				"required" => true,
				"description" => "Specify the name of the config.",
			}),
			// A default read from the context is not concrete when the schema is
			// published, so required keeps the parameter listed as required there.
			configNamespace => all!(parameter_schema(), obj! {
				"type" => string_type(),
				"default" => ctx().get("namespace"),
				"required" => true,
				"description" => "Specify the namespace of the config.",
			}),
			// The parameters naming one config.
			configParams => all!(params_schema(), obj! {
				"name" => configName.clone(),
				"namespace" => configNamespace.clone(),
			}),
			// The $params naming one config, from a step's params.
			configRef => open(obj! {
				params => any_type(),
				"name" => params.get("name").get("value"),
				"namespace" => params.get("namespace").get("value"),
			}),
			Let("ConfigStep") => all!(workflow_step_schema(), obj! {
				"category" => "Config Management",
			}),
		}.into_value()),
		with: vec![configStep.clone().into_value()],
		description: "Read a config, whichever holds it: a Config's Secret or a legacy one".into(),
		params: configParams.clone().into(),
		run: obj! {
			"output" => all!(CONFIG_READ_CONFIG, obj! {
				"$params" => all!(configRef.clone(), obj! {
					params => params_.clone(),
				}),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
