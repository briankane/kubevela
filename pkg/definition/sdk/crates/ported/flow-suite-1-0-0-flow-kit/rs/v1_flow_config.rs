// flow-config, decompiled by structured.DecompileCrate.
use vela_definitions::*;
use vela_definitions::source::*;

/// v1_flow_config publishes flow-config.
pub fn v1_flow_config() -> String {
	let cm = KUBE_GET.hidden("cm");
	SourceDefinition {
		name: "flow-config",
		imports: vec!["vela/kube"],
		description: "Reads a ConfigMap's data from the Application's own namespace.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Name of the ConfigMap, read from the Application's own namespace"),
		}).into(),
		schema: obj! {
			"data" => map_type(string_type()),
		}.into(),
		storage: obj! {
			"storageTTL" => "30s",
		}.into(),
		run: obj! {
			cm => call(KUBE_GET, KubeGetParams {
				cluster: ctx().get("cluster").into(),
				resource: as_val(config_map(obj! {
					"metadata" => obj! {
						"name" => p("name"),
						"namespace" => ctx().get("namespace"),
					},
				})),
				..Default::default()
			}),
			"output" => obj! {
				"data" => cm.returns().0.get("data"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
