// gated, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v2_gated publishes gated.
pub fn v2_gated() -> String {
	ComponentDefinition {
		name: "gated",
		description: "A trivial component that renders a single ConfigMap, installed only once its auxiliary tier is ready.".into(),
		params: decl(obj! {
			"message" => param_of(one_of!("hello from the readiness gate", string_type())).describe("message is the value stored in the ConfigMap.").default("hello from the readiness gate"),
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
