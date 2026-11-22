// take-over, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// take_over publishes take-over.
pub fn take_over() -> String {
	PolicyDefinition {
		name: "take-over",
		helpers: Some(obj! {
			// #RuleSelector picks the resources a rule of the resource policies applies to.
			"#RuleSelector" => obj! {
				Doc("componentNames?") => "+usage=Select resources by component names",
				"componentNames?" => list_type(string_type()),
				Doc("componentTypes?") => "+usage=Select resources by component types",
				"componentTypes?" => list_type(string_type()),
				Doc("oamTypes?") => "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
				"oamTypes?" => list_type(string_type()),
				Doc("traitTypes?") => "+usage=Select resources by trait types",
				"traitTypes?" => list_type(string_type()),
				Doc("resourceTypes?") => "+usage=Select resources by resource types (like Deployment)",
				"resourceTypes?" => list_type(string_type()),
				Doc("resourceNames?") => "+usage=Select resources by their names",
				"resourceNames?" => list_type(string_type()),
			},
			// #SelectorRule is a rule that is only its selector.
			"#SelectorRule" => obj! {
				Doc("selector") => "+usage=Specify how to select the targets of the rule",
				"selector" => cue("#RuleSelector"),
			},
			// SelectorRules is a policy whose rules are only selectors.
			Let("SelectorRules") => all!(policy_schema(), obj! {
				"params" => obj! {
					"rules" => obj! {
						"type" => cue("[...#SelectorRule]"),
					},
				},
			}),
		}.into_value()),
		with: vec![cue("SelectorRules").into_value()],
		description: "Configure the resources to be able to take over when it belongs to no application.".into(),
		params: decl(obj! {
			"rules" => raw_param(r#"{
	description: "Specify the list of rules to control take over strategy at resource level.\nThe selected resource will be able to be taken over by the current application when the resource belongs to no\none."
}"#),
		}).into(),
		..Default::default()
	}
	.publish()
}
