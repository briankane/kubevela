// share-cloud-resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// share_cloud_resource publishes share-cloud-resource.
pub fn share_cloud_resource() -> String {
	let envBindingParams = def("EnvBindingParams");
	let thisApp = def("ThisApp");
	let cloudResourceStep = local("CloudResourceStep");
	WorkflowStepDefinition {
		name: "share-cloud-resource",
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
		description: "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.".into(),
		params: decl(obj! {
			"placements" => param_of(list_type(obj! {
			optional("namespace") => string_type(),
			optional("cluster") => string_type(),
		})).describe("Declare the location to bind"),
		}).into(),
		idempotent: true.into(),
		run: obj! {
			"app" => OP_SHARE_CLOUD_RESOURCE.with(thisApp.clone()).with(obj! {
				"env" => p("env"),
				"policy" => p("policy"),
				"placements" => p("placements"),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
