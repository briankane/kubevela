// e2e-widget, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_e2e_widget publishes e2e-widget.
pub fn v1_e2e_widget() -> String {
	ComponentDefinition {
		name: "e2e-widget",
		description: "A trivial component that renders a single ConfigMap, used as an e2e crate fixture.".into(),
		params: decl(obj! {
			"message" => param_of(one_of!("hello from e2e-widget", string_type())).describe("message is the value stored in the ConfigMap.").default("hello from e2e-widget"),
		}).into(),
		workload: obj! {
			"definition" => config_map(obj! {}),
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"widget" => p("message"),
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
