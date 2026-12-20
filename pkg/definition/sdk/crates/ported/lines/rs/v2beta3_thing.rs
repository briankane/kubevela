// thing, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2beta3_thing publishes thing.
pub fn v2beta3_thing() -> String {
	ComponentDefinition {
		name: "thing",
		description: "The v2beta3 thing.".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"line" => "v2beta3",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
