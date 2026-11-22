// resource-update, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// resource_update publishes resource-update.
pub fn resource_update() -> String {
	Def {
		kind: "policy",
		name: "resource-update",
		helpers: Some(obj! {
			// #RuleSelector picks the resources a rule of the resource policies applies to.
			"#RuleSelector" => obj! {
				Doc("componentNames?") => "+usage=Select resources by component names",
				"componentNames?" => cue("[...string]"),
				Doc("componentTypes?") => "+usage=Select resources by component types",
				"componentTypes?" => cue("[...string]"),
				Doc("oamTypes?") => "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
				"oamTypes?" => cue("[...string]"),
				Doc("traitTypes?") => "+usage=Select resources by trait types",
				"traitTypes?" => cue("[...string]"),
				Doc("resourceTypes?") => "+usage=Select resources by resource types (like Deployment)",
				"resourceTypes?" => cue("[...string]"),
				Doc("resourceNames?") => "+usage=Select resources by their names",
				"resourceNames?" => cue("[...string]"),
			},
		}),
		spec: obj! {
			"description" => "Configure the update strategy for selected resources.",
			"params" => decl(obj! {
				"rules" => t::cue(r#"[...{
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
	// +usage=The update strategy for the target resources
	strategy: {
		// +usage=Specify the op for updating target resources
		op: *"patch" | "replace"
		// +usage=Specify which fields would trigger recreation when updated
		recreateFields?: [...string]
	}
}]"#).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
			}),
		},
		..Default::default()
	}
	.publish()
}
