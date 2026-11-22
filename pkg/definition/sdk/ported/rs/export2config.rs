// export2config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export2config publishes export2config.
pub fn export2config() -> String {
	WorkflowStepDefinition {
		name: "export2config",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			"#ExportCluster" => all!(parameter_schema(), obj! {
				"type" => string_type(),
				"default" => "",
			}),
		}.into_value()),
		description: "Export data to specified Kubernetes ConfigMap in your workflow.".into(),
		category: "Resource Management".into(),
		params: decl(obj! {
			"configName" => t::string().describe("Specify the name of the config map"),
			"namespace" => t::string().describe("Specify the namespace of the config map").optional(),
			"data" => t::cue("{}").describe("Specify the data of config map"),
			"cluster" => raw_param("#ExportCluster & {description: \"Specify the cluster of the config map\"}"),
		}).into(),
		run: obj! {
			"apply" => call(KUBE_APPLY, KubeApplyParams {
				value: as_val(obj! {
					"apiVersion" => "v1",
					"kind" => "ConfigMap",
					"metadata" => obj! {
						"namespace" => string_type().default(ctx().get("namespace")),
						"name" => p("configName"),
						If(p("namespace").is_set()) => obj! {
							"namespace" => p("namespace"),
						},
					},
					"data" => p("data"),
				}),
				cluster: p("cluster").into(),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
