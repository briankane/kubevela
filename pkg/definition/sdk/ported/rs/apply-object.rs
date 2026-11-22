// apply-object, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// apply_object publishes apply-object.
pub fn apply_object() -> String {
	WorkflowStepDefinition {
		name: "apply-object",
		imports: vec!["vela/kube"],
		description: "Apply raw kubernetes objects for your workflow steps".into(),
		category: "Resource Management".into(),
		params: decl(obj! {
			"value" => param_of(object_type()).describe("Specify Kubernetes native resource object to be applied"),
			"cluster" => t::string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		}).into(),
		run: obj! {
			"apply" => call(KUBE_APPLY, KubeApplyParams {
				value: p("value").into(),
				cluster: p("cluster").into(),
				..Default::default()
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
