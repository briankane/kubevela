// thing, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v10_thing publishes thing.
pub fn v10_thing() -> String {
	ComponentDefinition {
		name: "thing",
		description: "The v10 thing.".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"line" => "v10",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
