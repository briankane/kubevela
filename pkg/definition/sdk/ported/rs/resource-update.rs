// resource-update, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// resource_update publishes resource-update.
pub fn resource_update() -> String {
	let ruleSelector = def("RuleSelector");
	PolicyDefinition {
		name: "resource-update",
		helpers: Some(obj! {
			// #RuleSelector picks the resources a rule of the resource policies applies to.
			ruleSelector => obj! {
				Doc(optional("componentNames")) => usage("Select resources by component names"),
				optional("componentNames") => list_type(string_type()),
				Doc(optional("componentTypes")) => usage("Select resources by component types"),
				optional("componentTypes") => list_type(string_type()),
				Doc(optional("oamTypes")) => usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
				optional("oamTypes") => list_type(string_type()),
				Doc(optional("traitTypes")) => usage("Select resources by trait types"),
				optional("traitTypes") => list_type(string_type()),
				Doc(optional("resourceTypes")) => usage("Select resources by resource types (like Deployment)"),
				optional("resourceTypes") => list_type(string_type()),
				Doc(optional("resourceNames")) => usage("Select resources by their names"),
				optional("resourceNames") => list_type(string_type()),
			},
		}.into_value()),
		description: "Configure the update strategy for selected resources.".into(),
		params: decl(obj! {
			"rules" => param_of(list_type(obj! {
			Doc("selector") => usage("Specify how to select the targets of the rule"),
			"selector" => ruleSelector.clone(),
			Doc("strategy") => usage("The update strategy for the target resources"),
			"strategy" => obj! {
				Doc("op") => usage("Specify the op for updating target resources"),
				"op" => one_of!("replace").default("patch"),
				Doc(optional("recreateFields")) => usage("Specify which fields would trigger recreation when updated"),
				optional("recreateFields") => list_type(string_type()),
			},
		})).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
