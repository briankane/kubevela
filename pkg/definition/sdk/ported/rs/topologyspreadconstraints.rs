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
			Let("PodTrait") => trait_schema().with(obj! {
				"podDisruptive" => true,
				"appliesTo" => list_type(string_type()).default(arr![
					"deployments.apps",
					"statefulsets.apps",
					"daemonsets.apps",
					"jobs.batch",
				]),
			}),
			labelSelector => obj! {
				optional("matchLabels") => map_type(string_type()),
				optional("matchExpressions") => list_type(obj! {
					"key" => string_type(),
					"operator" => one_of!("NotIn", "Exists", "DoesNotExist").default("In"),
					optional("values") => list_type(string_type()),
				}),
			},
		}.into_value()),
		with: vec![podTrait.clone().into_value()],
		description: "Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.".into(),
		params: decl(obj! {
			"constraints" => param_of(list_type(obj! {
			"maxSkew" => marked(int_type()).usage("Describe the degree to which Pods may be unevenly distributed"),
			"topologyKey" => marked(string_type()).usage("Specify the key of node labels"),
			"whenUnsatisfiable" => marked(one_of!("ScheduleAnyway").default("DoNotSchedule")).usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
			"labelSelector" => marked(labelSelector.clone()).usage("labelSelector to find matching Pods"),
			optional("minDomains") => marked(int_type()).usage("Indicate a minimum number of eligible domains"),
			optional("matchLabelKeys") => marked(list_type(string_type())).usage("A list of pod label keys to select the pods over which spreading will be calculated"),
			optional("nodeAffinityPolicy") => marked(one_of!("Ignore").default("Honor")).usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
			optional("nodeTaintsPolicy") => marked(one_of!("Ignore").default("Honor")).usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
		})),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"topologySpreadConstraints" => list_for(p("constraints"), |constraint| obj! {
								"maxSkew" => constraint.get("maxSkew"),
								"topologyKey" => constraint.get("topologyKey"),
								"whenUnsatisfiable" => constraint.get("whenUnsatisfiable"),
								"labelSelector" => constraint.get("labelSelector"),
								..obj_for(arr![
									"nodeAffinityPolicy",
									"nodeTaintsPolicy",
									"minDomains",
									"matchLabelKeys",
								], |item| only_if(at(constraint.clone(), item.clone()).is_set(), obj! {
										key(item.clone()) => at(constraint.clone(), item.clone()),
									})),
							}),
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
