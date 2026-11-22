// apply-once, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// apply_once publishes apply-once.
pub fn apply_once() -> String {
	let ruleSelector = def("RuleSelector");
	PolicyDefinition {
		name: "apply-once",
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
		description: "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.".into(),
		params: decl(obj! {
			"enable" => t::bool().describe("Whether to enable apply-once for the whole application").default(false),
			"rules" => param_of(list_type(obj! {
			optional("selector") => marked(ruleSelector.clone()).usage("Specify how to select the targets of the rule"),
			"strategy" => marked(obj! {
				optional("affect") => marked(string_type()).usage("When the strategy takes effect,e.g. onUpdate、onStateKeep"),
				"path" => marked(list_type(string_type())).usage("Specify the path of the resource that allow configuration drift"),
			}).usage("Specify the strategy for configuring the resource level configuration drift behaviour"),
		})).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
