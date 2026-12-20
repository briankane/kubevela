// bucket, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2_bucket publishes bucket.
pub fn v2_bucket() -> String {
	ComponentDefinition {
		name: "bucket",
		description: "v2 of the bucket capability: renames tier to class and adds a required region.".into(),
		params: decl(obj! {
			"bucketName" => t::string(),
			"region" => t::string().describe("Required in v2 and absent from v1: the breaking change this line\nexists for."),
			"class" => t::one_of(&["standard", "premium", "archive"]).describe("v1's \"tier\" renamed, with a new allowed value.").default("standard"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"bucket" => p("bucketName"),
					"region" => p("region"),
					"class" => p("class"),
					"renderedBy" => "demo-store-v2-bucket",
					// Added in 1.1.0. An upgrade rewrites this definition in place.
					"crateVersion" => "1.1.0",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
