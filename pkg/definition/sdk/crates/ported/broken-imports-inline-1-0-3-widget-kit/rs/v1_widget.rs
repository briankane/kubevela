// widget, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_widget publishes widget.
pub fn v1_widget() -> String {
	ComponentDefinition {
		name: "widget",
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
				"data" => obj! {},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
