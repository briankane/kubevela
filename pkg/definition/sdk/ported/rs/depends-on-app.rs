// depends-on-app, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{ConfigMap, ConfigMapRef};

/// depends_on_app publishes depends-on-app.
pub fn depends_on_app() -> String {
	let apply = KUBE_APPLY.result("apply");
	let configMap = KUBE_READ.of(ConfigMapRef).result("configMap");
	let dependsOn = KUBE_READ.result("dependsOn");
	let template = local("template");
	WorkflowStepDefinition {
		name: "depends-on-app",
		imports: vec!["vela/builtin", "vela/kube"],
		description: "Wait for the specified Application to complete.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the dependent Application"),
			"namespace" => t::string().describe("Specify the namespace of the dependent Application"),
		}).into(),
		category: "Application Delivery".into(),
		idempotent: true.into(),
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
				If(dependsOn.returns().err().is_set()) => obj! {
					"configMap" => call(KUBE_READ.of(ConfigMapRef), KubeReadParamsOf::<ConfigMap> {
						value: as_val(config_map(obj! {
							"metadata" => obj! {
								"name" => p("name"),
								"namespace" => p("namespace"),
							},
						})),
						..Default::default()
					}),
					"template" => at(configMap.returns().value().data(), "application"),
					"apply" => call(KUBE_APPLY, KubeApplyParams {
						value: as_val(yaml::unmarshal(template.clone())),
						..Default::default()
					}),
					"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
						r#continue: as_val(first_of!(only_if(apply.returns().value().get(["status", "status"]).is_set(), eq(apply.returns().value().get(["status", "status"]), "running")), false)),
						..Default::default()
					}),
				},
				If(dependsOn.returns().err().is_unset()) => obj! {
					"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
						r#continue: as_val(first_of!(only_if(dependsOn.returns().value().get(["status", "status"]).is_set(), eq(dependsOn.returns().value().get(["status", "status"]), "running")), false)),
						..Default::default()
					}),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
