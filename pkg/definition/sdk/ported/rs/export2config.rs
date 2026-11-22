// export2config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export2config publishes export2config.
pub fn export2config() -> String {
	let exportCluster = def("ExportCluster");
	WorkflowStepDefinition {
		name: "export2config",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			exportCluster => all!(parameter_schema(), obj! {
				"type" => string_type(),
				"default" => "",
			}),
		}.into_value()),
		description: "Export data to specified Kubernetes ConfigMap in your workflow.".into(),
		category: "Resource Management".into(),
		params: decl(obj! {
			"configName" => t::string().describe("Specify the name of the config map"),
			"namespace" => t::string().describe("Specify the namespace of the config map").optional(),
			"data" => param_of(obj! {}).describe("Specify the data of config map"),
			"cluster" => all!(exportCluster.clone(), obj! {
				"description" => "Specify the cluster of the config map",
			}),
		}).into(),
		run: obj! {
			"apply" => call(KUBE_APPLY, KubeApplyParams {
				value: as_val(config_map(obj! {
					"metadata" => obj! {
						"namespace" => string_type().default(ctx().get("namespace")),
						"name" => p("configName"),
						If(p("namespace").is_set()) => obj! {
							"namespace" => p("namespace"),
						},
					},
					"data" => p("data"),
				})),
				cluster: p("cluster").into(),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
