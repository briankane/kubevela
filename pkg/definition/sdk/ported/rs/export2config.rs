// export2config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{ConfigMap, ConfigMapRef};

/// export2config publishes export2config.
pub fn export2config() -> String {
	let exportCluster = def("ExportCluster");
	WorkflowStepDefinition {
		name: "export2config",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			exportCluster => parameter_schema().with(obj! {
				"type" => string_type(),
				"default" => "",
			}),
		}.into_value()),
		description: "Export data to specified Kubernetes ConfigMap in your workflow.".into(),
		params: decl(obj! {
			"configName" => t::string().describe("Specify the name of the config map"),
			"namespace" => t::string().describe("Specify the namespace of the config map").optional(),
			"data" => param_of(obj! {}).describe("Specify the data of config map"),
			"cluster" => exportCluster.clone().with(obj! {
				"description" => "Specify the cluster of the config map",
			}),
		}).into(),
		category: "Resource Management".into(),
		run: obj! {
			"apply" => call(KUBE_APPLY.of(ConfigMapRef), KubeApplyParamsOf::<ConfigMap> {
				cluster: p("cluster").into(),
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
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
