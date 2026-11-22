// garbage-collect, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// garbage_collect publishes garbage-collect.
pub fn garbage_collect() -> String {
	PolicyDefinition {
		name: "garbage-collect",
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
		description: "Configure the garbage collect behaviour for the application.".into(),
		params: decl(obj! {
			"applicationRevisionLimit" => t::int().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
			"keepLegacyResource" => t::bool().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(false),
			"continueOnFailure" => t::bool().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(false),
			"rules" => t::cue(r#"[...{
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
	// +usage=Specify the strategy for target resource to recycle
	strategy: *"onAppUpdate" | "onAppDelete" | "never"
	// +usage=Specify the deletion propagation strategy for target resource to delete
	propagation?: "orphan" | "cascading"
}]"#).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
		}).into(),
		..Default::default()
	}
	.publish()
}
