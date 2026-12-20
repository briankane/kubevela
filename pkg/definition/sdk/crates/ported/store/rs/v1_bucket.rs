// bucket, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_bucket publishes bucket.
pub fn v1_bucket() -> String {
	ComponentDefinition {
		name: "bucket",
		description: "v1 bucket. Renders a ConfigMap.".into(),
		params: decl(obj! {
			"bucketName" => t::string(),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"bucket" => p("bucketName"),
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
