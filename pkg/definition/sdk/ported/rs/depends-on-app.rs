// depends-on-app, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// depends_on_app publishes depends-on-app.
pub fn depends_on_app() -> String {
	let apply = local("apply");
	let configMap = local("configMap");
	let dependsOn = local("dependsOn");
	let template = local("template");
	WorkflowStepDefinition {
		name: "depends-on-app",
		imports: vec!["vela/builtin", "vela/kube"],
		description: "Wait for the specified Application to complete.".into(),
		category: "Application Delivery".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the dependent Application"),
			"namespace" => t::string().describe("Specify the namespace of the dependent Application"),
		}).into(),
		run: obj! {
			"dependsOn" => call(KUBE_READ, KubeReadParams {
				value: as_val(application(obj! {
					"metadata" => obj! {
						"name" => p("name"),
						"namespace" => p("namespace"),
					},
				})),
				..Default::default()
			}),
			// An Application has no status.status until it is first reconciled, and the step waits for it.
			"load" => obj! {
				If(dependsOn.get("$returns").get("err").is_set()) => obj! {
					"configMap" => call(KUBE_READ, KubeReadParams {
						value: as_val(config_map(obj! {
							"metadata" => obj! {
								"name" => p("name"),
								"namespace" => p("namespace"),
							},
						})),
						..Default::default()
					}),
					"template" => at(configMap.get("$returns").get("value").get("data"), "application"),
					"apply" => call(KUBE_APPLY, KubeApplyParams {
						value: as_val(yaml::unmarshal(template.clone())),
						..Default::default()
					}),
					"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
						r#continue: as_val(first_of!(each(If(apply.get("$returns").get("value").get("status").get("status").is_set()), eq(apply.get("$returns").get("value").get("status").get("status"), "running")), false)),
						..Default::default()
					}),
				},
				If(not(dependsOn.get("$returns").get("err").is_set())) => obj! {
					"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
						r#continue: as_val(first_of!(each(If(dependsOn.get("$returns").get("value").get("status").get("status").is_set()), eq(dependsOn.get("$returns").get("value").get("status").get("status"), "running")), false)),
						..Default::default()
					}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
