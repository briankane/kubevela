// apply-deployment, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{Deployment, DeploymentRef};

/// apply_deployment publishes apply-deployment.
pub fn apply_deployment() -> String {
	let output = KUBE_APPLY.of(DeploymentRef).result("output");
	let readyReplicas = local("readyReplicas");
	WorkflowStepDefinition {
		name: "apply-deployment",
		imports: vec!["vela/builtin", "vela/kube"],
		description: "Apply deployment with specified image and cmd.".into(),
		alias: "".into(),
		category: "Resource Management".into(),
		params: decl(obj! {
			"image" => t::string(),
			"replicas" => t::int().default(1),
			"cluster" => t::string().default(""),
			"cmd" => t::list(t::string()).optional(),
		}).into(),
		run: obj! {
			"output" => call(KUBE_APPLY.of(DeploymentRef), KubeApplyParamsOf::<Deployment> {
				cluster: p("cluster").into(),
				value: as_val(deployment(obj! {
					"metadata" => obj! {
						"name" => ctx().get("stepName"),
						"namespace" => ctx().get("namespace"),
					},
					"spec" => obj! {
						"selector" => obj! {
							"matchLabels" => obj! {
								"workflow.oam.dev/step-name" => fmt!("{}-{}", ctx().get("name"), ctx().get("stepName")),
							},
						},
						"replicas" => p("replicas"),
						"template" => obj! {
							"metadata" => obj! {
								"labels" => obj! {
									"workflow.oam.dev/step-name" => fmt!("{}-{}", ctx().get("name"), ctx().get("stepName")),
								},
							},
							"spec" => obj! {
								"containers" => arr![
									obj! {
										"name" => ctx().get("stepName"),
										"image" => p("image"),
										If(p("cmd").is_set()) => obj! {
											"command" => p("cmd"),
										},
									},
								],
							},
						},
					},
				})),
				..Default::default()
			}),
			// Kubernetes omits readyReplicas while it is zero.
			Let("readyReplicas") => or_else(output.returns().value().status().ready_replicas(), 0),
			"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
				r#continue: as_val(eq(readyReplicas.clone(), p("replicas"))),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
