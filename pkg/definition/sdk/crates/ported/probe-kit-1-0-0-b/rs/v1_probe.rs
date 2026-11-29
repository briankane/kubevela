// probe, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_probe publishes probe.
pub fn v1_probe() -> String {
	ComponentDefinition {
		name: "probe",
		description: "probe-kit v1 probe (build b).".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"build" => "b",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
