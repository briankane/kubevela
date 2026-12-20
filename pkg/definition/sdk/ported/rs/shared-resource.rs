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
				optional("componentNames") => marked(list_type(string_type())).usage("Select resources by component names"),
				optional("componentTypes") => marked(list_type(string_type())).usage("Select resources by component types"),
				optional("oamTypes") => marked(list_type(string_type())).usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
				optional("traitTypes") => marked(list_type(string_type())).usage("Select resources by trait types"),
				optional("resourceTypes") => marked(list_type(string_type())).usage("Select resources by resource types (like Deployment)"),
				optional("resourceNames") => marked(list_type(string_type())).usage("Select resources by their names"),
			},
			// #SelectorRule is a rule that is only its selector.
			selectorRule => obj! {
				"selector" => marked(ruleSelector.clone()).usage("Specify how to select the targets of the rule"),
			},
			// SelectorRules is a policy whose rules are only selectors.
			Let("SelectorRules") => policy_schema().with(obj! {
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
