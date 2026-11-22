// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// topologyspreadconstraints publishes topologyspreadconstraints.
pub fn topologyspreadconstraints() -> String {
	let labelSelector = def("LabelSelector");
	let podTrait = local("PodTrait");
	TraitDefinition {
		name: "topologyspreadconstraints",
		helpers: Some(obj! {
			// A trait patching the pod template of the common pod-owning workloads, which
			// restarts their pods.
			Let("PodTrait") => all!(trait_schema(), obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			labelSelector => obj! {
				optional("matchLabels") => cue(r#"{
	[string]: string
}"#),
				optional("matchExpressions") => cue(r#"[...{
	key:      string
	operator: *"In" | "NotIn" | "Exists" | "DoesNotExist"
	values?: [...string]
}]"#),
			},
		}.into_value()),
		with: vec![podTrait.clone().into_value()],
		description: "Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"constraints" => t::cue(r#"[...{
	// +usage=Describe the degree to which Pods may be unevenly distributed
	maxSkew: int
	// +usage=Specify the key of node labels
	topologyKey: string
	// +usage=Indicate how to deal with a Pod if it doesn't satisfy the spread constraint
	whenUnsatisfiable: *"DoNotSchedule" | "ScheduleAnyway"
	// +usage=labelSelector to find matching Pods
	labelSelector: #LabelSelector
	// +usage=Indicate a minimum number of eligible domains
	minDomains?: int
	// +usage=A list of pod label keys to select the pods over which spreading will be calculated
	matchLabelKeys?: [...string]
	// +usage=Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew
	nodeAffinityPolicy?: *"Honor" | "Ignore"
	// +usage=Indicate how we will treat node taints when calculating pod topology spread skew
	nodeTaintsPolicy?: *"Honor" | "Ignore"
}]"#),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"topologySpreadConstraints" => cue(r#"[for v in params.constraints.value {
	maxSkew:           v.maxSkew
	topologyKey:       v.topologyKey
	whenUnsatisfiable: v.whenUnsatisfiable
	labelSelector:     v.labelSelector
	for k in ["nodeAffinityPolicy", "nodeTaintsPolicy", "minDomains", "matchLabelKeys"] if v[k] != _|_ {(k): v[k]}
}]"#),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
