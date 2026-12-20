// dial, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2_dial publishes dial.
pub fn v2_dial() -> String {
	ComponentDefinition {
		name: "dial",
		description: "".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"line" => "v2",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
