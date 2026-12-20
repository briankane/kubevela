// read-only, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// read_only publishes read-only.
pub fn read_only() -> String {
	let ruleSelector = def("RuleSelector");
	let selectorRule = def("SelectorRule");
	let selectorRules = local("SelectorRules");
	PolicyDefinition {
		name: "read-only",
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
		description: "Configure the resources to be read-only in the application (no update / state-keep).".into(),
		params: decl(obj! {
			"rules" => obj! {
				"description" => "Specify the list of rules to control read only strategy at resource level.\nThe selected resource will be read-only to the current application. If the target resource does\nnot exist, error will be raised.",
			},
		}).into(),
		..Default::default()
	}
	.publish()
}
