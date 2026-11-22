// deploy-cloud-resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// deploy_cloud_resource publishes deploy-cloud-resource.
pub fn deploy_cloud_resource() -> String {
	WorkflowStepDefinition {
		name: "deploy-cloud-resource",
		imports: vec!["vela/op"],
		helpers: Some(obj! {
			// The env-binding policy and env a cloud resource is delivered through.
			"#EnvBindingParams" => all!(cue("definition.#Params"), obj! {
				"policy" => obj! {
					"type" => cue("string"),
					"default" => "",
					"description" => "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used",
				},
				"env" => obj! {
					"type" => cue("string"),
					"required" => true,
					"description" => "Declare the name of the env in policy",
				},
			}),
			// The Application the step runs in.
			"#ThisApp" => cue(r#"{
	namespace: context.namespace
	name:      context.name
	...
}"#),
			Let("CloudResourceStep") => all!(cue("definition.#WorkflowStep"), obj! {
				"category" => "Application Delivery",
				"scope" => "Application",
				"params" => cue("#EnvBindingParams"),
			}),
		}.into_value()),
		with: vec![cue("CloudResourceStep").into_value()],
		description: "Deploy cloud resource and deliver secret to multi clusters.".into(),
		// Declared here so run can read it: a reference resolves lexically.
		params: cue("#EnvBindingParams").into(),
		run: obj! {
			"app" => all!(cue("op.#DeployCloudResource"), cue("#ThisApp"), obj! {
				"env" => p("env"),
				"policy" => p("policy"),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
