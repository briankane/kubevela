// widget, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1beta1_widget publishes widget.
pub fn v1beta1_widget() -> String {
	ComponentDefinition {
		name: "widget",
		description: "widget-kit-inline v1beta1 preview Widget (line disabled).".into(),
		params: decl(obj! {
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"line" => "v1beta1",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
