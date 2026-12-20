// widget, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_widget publishes widget.
pub fn v1_widget() -> String {
	ComponentDefinition {
		name: "widget",
		description: "widget-kit-inline v1 Widget: a Widget custom resource plus a ConfigMap card.".into(),
		params: decl(obj! {
			"color" => t::one_of(&["blue", "red", "green"]).describe("Widget colour").default("blue"),
			"replicas" => param_of(one_of!(1, int_type().min(1).max(3))).describe("Replica count recorded on the Widget").default(1),
		}).into(),
		outputs: obj! {
			"card" => obj! {
				"resource" => config_map(obj! {
					"metadata" => obj! {
						"name" => fmt!("{}-card", ctx().get("name")),
					},
					"data" => obj! {
						"crate" => "widget-kit-inline",
						"line" => "v1",
						"color" => p("color"),
					},
				}),
			},
		}.into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => obj! {
				"apiVersion" => "kitinline.example.com/v1alpha1",
				"kind" => "Widget",
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"spec" => obj! {
					"apiLine" => "v1",
					"classRef" => "widget-kit-inline-v1-standard",
					"color" => p("color"),
					"replicas" => p("replicas"),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
