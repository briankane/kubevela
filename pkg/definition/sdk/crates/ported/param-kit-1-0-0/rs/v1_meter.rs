// meter, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_meter publishes meter.
pub fn v1_meter() -> String {
	ComponentDefinition {
		name: "meter",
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
					"line" => "v1",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
