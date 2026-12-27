// apply-deployment, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;
use vela_definitions::k8s::{Deployment, DeploymentRef};

/// apply_deployment publishes apply-deployment.
pub fn apply_deployment() -> String {
	let place = hidden("place");
	let at_ = local("at");
	let output = KUBE_APPLY.of(DeploymentRef).result("output");
	let readyReplicas = local("readyReplicas");
	WorkflowStepDefinition {
		name: "apply-deployment",
		imports: vec!["vela/builtin", "vela/kube"],
		description: "Apply deployment with specified image and cmd.".into(),
		alias: "".into(),
		params: decl(obj! {
			"image" => t::string(),
			"replicas" => t::int().default(1),
			"cluster" => t::string().default(""),
			"environment" => t::string().describe("The project's environment to use, in place of a namespace").optional(),
			"cmd" => t::list(t::string()).optional(),
		}).into(),
		category: "Resource Management".into(),
		idempotent: true.into(),
		run: obj! {
			// The environment's namespace and cluster, or those given.
			place => obj! {
				If(p("environment").is_unset()) => obj! {
					"namespace" => ctx().get("namespace"),
					"cluster" => p("cluster"),
				},
				If(p("environment").is_set()) => obj! {
					Let("at") => or_else(at(ctx().get(["project", "environments"]), p("environment")), fail(fmt!("the project has no environment {}", p("environment")))),
					"namespace" => at_.get("namespace"),
					"cluster" => first_of!(only_if(and(eq(p("cluster"), ""), eq(len(at_.get("clusters")), 1)), at(at_.get("clusters"), 0)), only_if(eq(p("cluster"), ""), fail(fmt!("environment {} is on several clusters: set cluster", p("environment")))), only_if(list::contains(at_.get("clusters"), p("cluster")), p("cluster")), fail(fmt!("environment {} is not on cluster {}", p("environment"), p("cluster")))),
				},
			},
			"output" => call(KUBE_APPLY.of(DeploymentRef), KubeApplyParamsOf::<Deployment> {
				cluster: place.get("cluster").into(),
				value: as_val(deployment(obj! {
					"metadata" => obj! {
						"name" => ctx().get("stepName"),
						"namespace" => place.get("namespace"),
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
