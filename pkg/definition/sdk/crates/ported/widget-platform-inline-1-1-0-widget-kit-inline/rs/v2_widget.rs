// widget, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2_widget publishes widget.
pub fn v2_widget() -> String {
	ComponentDefinition {
		name: "widget",
		description: "widget-kit-inline v2 Widget (size-based, premium class).".into(),
		alias: "".into(),
		params: decl(obj! {
			"size" => t::one_of(&["S", "M", "L"]).describe("Widget size"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => obj! {
				"apiVersion" => "kitinline.example.com/v1alpha1",
				"kind" => "Widget",
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"spec" => obj! {
					"apiLine" => "v2",
					"classRef" => "widget-kit-inline-v2-premium",
					"size" => p("size"),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
