// apply-once, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// apply_once publishes apply-once.
pub fn apply_once() -> String {
	PolicyDefinition {
		name: "apply-once",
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
		}.into_value()),
		description: "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.".into(),
		params: decl(obj! {
			"enable" => t::bool().describe("Whether to enable apply-once for the whole application").default(false),
			"rules" => t::cue(r#"[...{
	// +usage=Specify how to select the targets of the rule
	selector?: #RuleSelector
	// +usage=Specify the strategy for configuring the resource level configuration drift behaviour
	strategy: {
		// +usage=When the strategy takes effect,e.g. onUpdate、onStateKeep
		affect?: string
		// +usage=Specify the path of the resource that allow configuration drift
		path: [...string]
	}
}]"#).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
