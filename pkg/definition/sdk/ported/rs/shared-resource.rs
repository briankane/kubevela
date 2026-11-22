// shared-resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// shared_resource publishes shared-resource.
pub fn shared_resource() -> String {
	PolicyDefinition {
		name: "shared-resource",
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
		description: "Configure the resources to be sharable across applications.".into(),
		params: decl(obj! {
			"rules" => raw_param(r#"{
	description: "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)"
}"#),
		}).into(),
		..Default::default()
	}
	.publish()
}
