// share-cloud-resource, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// share_cloud_resource publishes share-cloud-resource.
pub fn share_cloud_resource() -> String {
	WorkflowStepDefinition {
		name: "share-cloud-resource",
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
		description: "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.".into(),
		params: decl(obj! {
			"placements" => t::cue(r#"[...{
	namespace?: string
	cluster?:   string
}]"#).describe("Declare the location to bind"),
		}).into(),
		run: obj! {
			"app" => all!(cue("op.#ShareCloudResource"), cue("#ThisApp"), obj! {
				"env" => p("env"),
				"policy" => p("policy"),
				"placements" => p("placements"),
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
