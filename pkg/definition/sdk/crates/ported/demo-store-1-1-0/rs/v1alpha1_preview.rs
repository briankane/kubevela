// preview, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1alpha1_preview publishes preview.
pub fn v1alpha1_preview() -> String {
	ComponentDefinition {
		name: "preview",
		description: "Experimental capability, shipped but not installed.".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"renderedBy" => "demo-store-v1alpha1-preview",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
