// export2config, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// export2config publishes export2config.
pub fn export2config() -> String {
	Def {
		kind: "workflow-step",
		name: "export2config",
		imports: vec!["vela/kube"],
		helpers: Some(obj! {
			"#ExportCluster" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue("string"),
				"default" => "",
			}),
		}),
		spec: obj! {
			"description" => "Export data to specified Kubernetes ConfigMap in your workflow.",
			"category" => "Resource Management",
			"params" => decl(obj! {
				"configName" => t::string().describe("Specify the name of the config map"),
				"namespace" => t::string().describe("Specify the namespace of the config map").optional(),
				"data" => t::cue("{}").describe("Specify the data of config map"),
				"cluster" => raw_param("#ExportCluster & {description: \"Specify the cluster of the config map\"}"),
			}),
			"run" => obj! {
				"apply" => call(KUBE_APPLY, KubeApplyParams {
					value: as_val(obj! {
						"apiVersion" => "v1",
						"kind" => "ConfigMap",
						"metadata" => obj! {
							"namespace" => cue("*context.namespace | string"),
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
			},
		},
		..Default::default()
	}
	.publish()
}
