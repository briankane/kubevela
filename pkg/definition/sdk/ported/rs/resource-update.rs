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
				optional("componentNames") => marked(list_type(string_type())).usage("Select resources by component names"),
				optional("componentTypes") => marked(list_type(string_type())).usage("Select resources by component types"),
				optional("oamTypes") => marked(list_type(string_type())).usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
				optional("traitTypes") => marked(list_type(string_type())).usage("Select resources by trait types"),
				optional("resourceTypes") => marked(list_type(string_type())).usage("Select resources by resource types (like Deployment)"),
				optional("resourceNames") => marked(list_type(string_type())).usage("Select resources by their names"),
			},
		}.into_value()),
		description: "Configure the update strategy for selected resources.".into(),
		params: decl(obj! {
			"rules" => param_of(list_type(obj! {
			"selector" => marked(ruleSelector.clone()).usage("Specify how to select the targets of the rule"),
			"strategy" => marked(obj! {
				"op" => marked(one_of!("replace").default("patch")).usage("Specify the op for updating target resources"),
				optional("recreateFields") => marked(list_type(string_type())).usage("Specify which fields would trigger recreation when updated"),
			}).usage("The update strategy for the target resources"),
		})).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
