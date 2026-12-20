// bucket, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_bucket publishes bucket.
pub fn v1_bucket() -> String {
	ComponentDefinition {
		name: "bucket",
		description: "v1 of the bucket capability: renders a ConfigMap standing in for a storage bucket.".into(),
		params: decl(obj! {
			"bucketName" => t::string().describe("Name recorded for the bucket. Required, no default."),
			"tier" => t::one_of(&["standard", "premium"]).describe("Optional tier label. The \"*\" marks the default.").default("standard"),
		}).into(),
		outputs: obj! {
			"marker" => obj! {
				"resource" => config_map(obj! {
					"metadata" => obj! {
						"name" => add(ctx().get("name"), "-marker"),
					},
					"data" => obj! {
						"line" => "v1",
					},
				}),
			},
		}.into(),
		// output is the single main resource the component renders.
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"bucket" => p("bucketName"),
					// Pinning the line into the rendered object is what makes a v1
					// vs v2 install visible in the cluster without reading labels.
					"renderedBy" => "demo-store-v1-bucket",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
