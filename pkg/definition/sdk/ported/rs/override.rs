// override, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// r#override publishes override.
pub fn r#override() -> String {
	Def {
		kind: "policy",
		name: "override",
		helpers: Some(obj! {
			"#PatchParams" => obj! {
				Doc("name?") => "+usage=Specify the name of the patch component, if empty, all components will be merged",
				"name?" => cue("string"),
				Doc("type?") => "+usage=Specify the type of the patch component.",
				"type?" => cue("string"),
				Doc("properties?") => "+usage=Specify the properties to override.",
				"properties?" => cue("{...}"),
				Doc("traits?") => "+usage=Specify the traits to override.",
				"traits?" => cue(r#"[...{
	// +usage=Specify the type of the trait to be patched.
	type: string
	// +usage=Specify the properties to override.
	properties?: {...}
	// +usage=Specify if the trait should be remove, default false
	disable: *false | bool
}]"#),
			},
		}),
		spec: obj! {
			"description" => "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
			"params" => decl(obj! {
				"components" => t::cue("[...#PatchParams]").describe("Specify the overridden component configuration."),
				"selector" => t::list(t::string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
			}),
		},
		..Default::default()
	}
	.publish()
}
