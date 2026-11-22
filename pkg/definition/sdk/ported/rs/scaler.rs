// scaler, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// scaler publishes scaler.
pub fn scaler() -> String {
	Def {
		kind: "trait",
		name: "scaler",
		spec: obj! {
			"description" => "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.",
			"podDisruptive" => false,
			"appliesTo" => arr![
				"deployments.apps",
				"statefulsets.apps",
			],
			"params" => decl(obj! {
				"replicas" => t::int().describe("Specify the number of workload").default(1),
			}),
			Doc("patch") => "+patchStrategy=retainKeys",
			"patch" => obj! {
				"spec" => obj! {
					"replicas" => p("replicas"),
				},
			},
		},
		..Default::default()
	}
	.publish()
}
