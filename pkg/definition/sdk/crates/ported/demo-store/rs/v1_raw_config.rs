// raw-config, decompiled by structured.DecompileCrate.
use vela_definitions::*;

/// v1_raw_config publishes raw-config.
pub fn v1_raw_config() -> String {
	ComponentDefinition {
		name: "raw-config",
		description: "Definition shipped as raw YAML rather than CUE.".into(),
		alias: "".into(),
		params: decl(obj! {
			"value" => param_of(one_of!("raw", string_type())).describe("Value written into the rendered ConfigMap.").default("raw"),
		}).into(),
		workload: obj! {
			"type" => "autodetects.core.oam.dev",
			"resource" => config_map(obj! {
				"metadata" => obj! {
					"name" => ctx().get("name"),
				},
				"data" => obj! {
					"value" => p("value"),
					"renderedBy" => "demo-store-v1-raw-config",
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
