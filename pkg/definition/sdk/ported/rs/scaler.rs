// scaler, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// scaler publishes scaler.
pub fn scaler() -> String {
	TraitDefinition {
		name: "scaler",
		description: "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"replicas" => t::int().describe("Specify the number of workload").default(1),
		}).into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
		].into(),
		patch: marked(obj! {
			"spec" => obj! {
				"replicas" => p("replicas"),
			},
		}).patch_strategy("retainKeys").into(),
		..Default::default()
	}
	.publish()
}
