// archive, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_archive publishes archive.
pub fn v1_archive() -> String {
	ComponentDefinition {
		name: "archive",
		description: "Cold storage capability, added in crate version 1.1.0.".into(),
		params: decl(obj! {
			"name" => t::string(),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"archive" => p("name"),
					"renderedBy" => "demo-store-v1-archive",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
