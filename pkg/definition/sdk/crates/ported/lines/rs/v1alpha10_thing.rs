// thing, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1alpha10_thing publishes thing.
pub fn v1alpha10_thing() -> String {
	ComponentDefinition {
		name: "thing",
		description: "The v1alpha10 thing.".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"line" => "v1alpha10",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
