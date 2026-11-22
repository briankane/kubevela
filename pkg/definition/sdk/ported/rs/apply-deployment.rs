// apply-deployment, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// apply_deployment publishes apply-deployment.
pub fn apply_deployment() -> String {
	Def {
		kind: "workflow-step",
		name: "apply-deployment",
		imports: vec!["vela/builtin", "vela/kube"],
		spec: obj! {
			"description" => "Apply deployment with specified image and cmd.",
			"alias" => "",
			"category" => "Resource Management",
			"params" => decl(obj! {
				"image" => t::string(),
				"replicas" => t::int().default(1),
				"cluster" => t::string().default(""),
				"cmd" => t::list(t::string()).optional(),
			}),
			"run" => obj! {
				"output" => call(KUBE_APPLY, KubeApplyParams {
					cluster: p("cluster").into(),
					value: as_val(obj! {
						"apiVersion" => "apps/v1",
						"kind" => "Deployment",
						"metadata" => obj! {
							"name" => ctx().get("stepName"),
							"namespace" => ctx().get("namespace"),
						},
						"spec" => obj! {
							"selector" => obj! {
								"matchLabels" => obj! {
									"workflow.oam.dev/step-name" => cue("\"\\(context.name)-\\(context.stepName)\""),
								},
							},
							"replicas" => p("replicas"),
							"template" => obj! {
								"metadata" => obj! {
									"labels" => obj! {
										"workflow.oam.dev/step-name" => cue("\"\\(context.name)-\\(context.stepName)\""),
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
					}),
					..Default::default()
				}),
				// Kubernetes omits readyReplicas while it is zero.
				Let("readyReplicas") => cue("[if output.$returns.value.status.readyReplicas != _|_ {output.$returns.value.status.readyReplicas}, 0][0]"),
				"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
					r#continue: as_val(eq(cue("readyReplicas"), p("replicas"))),
					..Default::default()
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
