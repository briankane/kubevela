// scaler, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// scaler publishes scaler.
pub fn scaler() -> String {
	TraitDefinition {
		name: "scaler",
		more: obj! {
			Doc("patch") => patch_strategy("retainKeys"),
		},
		description: "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
		].into(),
		params: decl(obj! {
			"replicas" => t::int().describe("Specify the number of workload").default(1),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"replicas" => p("replicas"),
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
