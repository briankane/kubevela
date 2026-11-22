// apply-object, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// apply_object publishes apply-object.
pub fn apply_object() -> String {
	Def {
		kind: "workflow-step",
		name: "apply-object",
		imports: vec!["vela/kube"],
		spec: obj! {
			"description" => "Apply raw kubernetes objects for your workflow steps",
			"category" => "Resource Management",
			"params" => decl(obj! {
				"value" => t::cue("{...}").describe("Specify Kubernetes native resource object to be applied"),
				"cluster" => t::string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
			}),
			"run" => obj! {
				"apply" => call(KUBE_APPLY, KubeApplyParams {
					value: p("value").into(),
					cluster: p("cluster").into(),
					..Default::default()
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
