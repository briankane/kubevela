// garbage-collect, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// garbage_collect publishes garbage-collect.
pub fn garbage_collect() -> String {
	let ruleSelector = def("RuleSelector");
	PolicyDefinition {
		name: "garbage-collect",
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
		description: "Configure the garbage collect behaviour for the application.".into(),
		params: decl(obj! {
			"applicationRevisionLimit" => t::int().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
			"keepLegacyResource" => t::bool().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(false),
			"continueOnFailure" => t::bool().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(false),
			"rules" => param_of(list_type(obj! {
			"selector" => marked(ruleSelector.clone()).usage("Specify how to select the targets of the rule"),
			"strategy" => marked(one_of!("onAppDelete", "never").default("onAppUpdate")).usage("Specify the strategy for target resource to recycle"),
			optional("propagation") => marked(enum_type!("orphan", "cascading")).usage("Specify the deletion propagation strategy for target resource to delete"),
		})).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
