// shared-resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// shared_resource publishes shared-resource.
pub fn shared_resource() -> String {
	let ruleSelector = def("RuleSelector");
	let selectorRule = def("SelectorRule");
	let selectorRules = local("SelectorRules");
	PolicyDefinition {
		name: "shared-resource",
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
			// #SelectorRule is a rule that is only its selector.
			selectorRule => obj! {
				Doc("selector") => usage("Specify how to select the targets of the rule"),
				"selector" => ruleSelector.clone(),
			},
			// SelectorRules is a policy whose rules are only selectors.
			Let("SelectorRules") => all!(policy_schema(), obj! {
				"params" => obj! {
					"rules" => obj! {
						"type" => list_type(selectorRule.clone()),
					},
				},
			}),
		}.into_value()),
		with: vec![selectorRules.clone().into_value()],
		description: "Configure the resources to be sharable across applications.".into(),
		params: decl(obj! {
			"rules" => obj! {
				"description" => "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)",
			},
		}).into(),
		..Default::default()
	}
	.publish()
}
