// thing, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_thing publishes thing.
pub fn v1_thing() -> String {
	ComponentDefinition {
		name: "thing",
		description: "The v1 thing.".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"line" => "v1",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
