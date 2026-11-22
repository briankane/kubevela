// override, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// r#override publishes override.
pub fn r#override() -> String {
	let patchParams = def("PatchParams");
	PolicyDefinition {
		name: "override",
		helpers: Some(obj! {
			patchParams => obj! {
				Doc(optional("name")) => usage("Specify the name of the patch component, if empty, all components will be merged"),
				optional("name") => string_type(),
				Doc(optional("type")) => usage("Specify the type of the patch component."),
				optional("type") => string_type(),
				Doc(optional("properties")) => usage("Specify the properties to override."),
				optional("properties") => object_type(),
				Doc(optional("traits")) => usage("Specify the traits to override."),
				optional("traits") => list_type(obj! {
					Doc("type") => usage("Specify the type of the trait to be patched."),
					"type" => string_type(),
					Doc(optional("properties")) => usage("Specify the properties to override."),
					optional("properties") => object_type(),
					Doc("disable") => usage("Specify if the trait should be remove, default false"),
					"disable" => bool_type().default(false),
				}),
			},
		}.into_value()),
		description: "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.".into(),
		params: decl(obj! {
			"components" => param_of(list_type(patchParams.clone())).describe("Specify the overridden component configuration."),
			"selector" => t::list(t::string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
