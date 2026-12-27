// deploy-cloud-resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// deploy_cloud_resource publishes deploy-cloud-resource.
pub fn deploy_cloud_resource() -> String {
	let envBindingParams = def("EnvBindingParams");
	let thisApp = def("ThisApp");
	let cloudResourceStep = local("CloudResourceStep");
	WorkflowStepDefinition {
		name: "deploy-cloud-resource",
		imports: vec!["vela/op"],
		helpers: Some(obj! {
			// The env-binding policy and env a cloud resource is delivered through.
			envBindingParams => params_schema().with(obj! {
				"policy" => obj! {
					"type" => string_type(),
					"default" => "",
					"description" => "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used",
				},
				"env" => obj! {
					"type" => string_type(),
					"required" => true,
					"description" => "Declare the name of the env in policy",
				},
			}),
			// The Application the step runs in.
			thisApp => open(obj! {
				"namespace" => ctx().get("namespace"),
				"name" => ctx().get("name"),
			}),
			Let("CloudResourceStep") => workflow_step_schema().with(obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
				"params" => envBindingParams.clone(),
			}),
		}.into_value()),
		with: vec![cloudResourceStep.clone().into_value()],
		description: "Deploy cloud resource and deliver secret to multi clusters.".into(),
		// Declared here so run can read it: a reference resolves lexically.
		params: envBindingParams.clone().into(),
		idempotent: true.into(),
		run: obj! {
			"app" => OP_DEPLOY_CLOUD_RESOURCE.with(thisApp.clone()).with(obj! {
				"env" => p("env"),
				"policy" => p("policy"),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
