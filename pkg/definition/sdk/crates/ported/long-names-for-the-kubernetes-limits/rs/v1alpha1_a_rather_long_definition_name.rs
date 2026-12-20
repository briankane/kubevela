// a-rather-long-definition-name, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1alpha1_a_rather_long_definition_name publishes a-rather-long-definition-name.
pub fn v1alpha1_a_rather_long_definition_name() -> String {
	ComponentDefinition {
		name: "a-rather-long-definition-name",
		description: "Installed as a name of 76 characters.".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"ok" => "yes",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
