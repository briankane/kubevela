// deploy, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// deploy publishes deploy.
pub fn deploy() -> String {
	let deliveryStep = local("DeliveryStep");
	WorkflowStepDefinition {
		name: "deploy",
		imports: vec!["vela/builtin", "vela/multicluster"],
		helpers: Some(obj! {
			// A step delivering the Application's own components.
			Let("DeliveryStep") => workflow_step_schema().with(obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
			}),
		}.into_value()),
		with: vec![deliveryStep.clone().into_value()],
		description: "A powerful and unified deploy step for components multi-cluster delivery with policies.".into(),
		params: decl(obj! {
			"auto" => t::bool().describe("If set to false, the workflow will suspend automatically before this step, default to be true.").default(true),
			"policies" => t::list(t::string()).describe("Declare the policies that used for this deployment. If not specified, the components will be deployed to the hub cluster.").default_from(arr![]),
			"parallelism" => t::int().describe("Maximum number of concurrent delivered components.").default(5),
			"ignoreTerraformComponent" => t::bool().describe("If set false, this step will apply the components with the terraform workload.").default(true),
		}).into(),
		idempotent: true.into(),
		run: obj! {
			If(eq(p("auto"), false)) => obj! {
				"suspend" => call(BUILTIN_SUSPEND, BuiltinSuspendParams {
					message: as_val(fmt!("Waiting approval to the deploy step \"{}\"", ctx().get("stepName"))),
					..Default::default()
				}),
			},
			"deploy" => call(MULTICLUSTER_DEPLOY, MulticlusterDeployParams {
				policies: p("policies").into(),
				parallelism: p("parallelism").into(),
				ignore_terraform_component: p("ignoreTerraformComponent").into(),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
