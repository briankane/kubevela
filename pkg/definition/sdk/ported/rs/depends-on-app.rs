// depends-on-app, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// depends_on_app publishes depends-on-app.
pub fn depends_on_app() -> String {
	Def {
		kind: "workflow-step",
		name: "depends-on-app",
		imports: vec!["encoding/yaml", "vela/builtin", "vela/kube"],
		spec: obj! {
			"description" => "Wait for the specified Application to complete.",
			"category" => "Application Delivery",
			"params" => decl(obj! {
				"name" => t::string().describe("Specify the name of the dependent Application"),
				"namespace" => t::string().describe("Specify the namespace of the dependent Application"),
			}),
			"run" => obj! {
				"dependsOn" => call(KUBE_READ, KubeReadParams {
					value: as_val(obj! {
						"apiVersion" => "core.oam.dev/v1beta1",
						"kind" => "Application",
						"metadata" => obj! {
							"name" => p("name"),
							"namespace" => p("namespace"),
						},
					}),
					..Default::default()
				}),
				// An Application has no status.status until it is first reconciled, and the step waits for it.
				"load" => obj! {
					If(cue("dependsOn.$returns.err").is_set()) => obj! {
						"configMap" => call(KUBE_READ, KubeReadParams {
							value: as_val(obj! {
								"apiVersion" => "v1",
								"kind" => "ConfigMap",
								"metadata" => obj! {
									"name" => p("name"),
									"namespace" => p("namespace"),
								},
							}),
							..Default::default()
						}),
						"template" => cue("configMap.$returns.value.data[\"application\"]"),
						"apply" => call(KUBE_APPLY, KubeApplyParams {
							value: cue("yaml.Unmarshal(template)").into(),
							..Default::default()
						}),
						"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
							r#continue: cue("[if apply.$returns.value.status.status != _|_ {apply.$returns.value.status.status == \"running\"}, false][0]").into(),
							..Default::default()
						}),
					},
					If(not(cue("dependsOn.$returns.err").is_set())) => obj! {
						"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
							r#continue: cue("[if dependsOn.$returns.value.status.status != _|_ {dependsOn.$returns.value.status.status == \"running\"}, false][0]").into(),
							..Default::default()
						}),
					},
				},
			},
		},
		..Default::default()
	}
	.publish()
}
