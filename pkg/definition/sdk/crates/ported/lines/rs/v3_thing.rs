// thing, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v3_thing publishes thing.
pub fn v3_thing() -> String {
	ComponentDefinition {
		name: "thing",
		description: "The v3 thing.".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"line" => "v3",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
