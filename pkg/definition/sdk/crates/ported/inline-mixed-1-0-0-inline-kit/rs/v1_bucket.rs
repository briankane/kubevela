// bucket, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_bucket publishes bucket.
pub fn v1_bucket() -> String {
	ComponentDefinition {
		name: "bucket",
		description: "".into(),
		alias: "".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"definition" => config_map(obj! {}),
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"origin" => "inline-kit",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
