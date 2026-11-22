// topologyspreadconstraints, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// topologyspreadconstraints publishes topologyspreadconstraints.
pub fn topologyspreadconstraints() -> String {
	let labelSelector = def("LabelSelector");
	let podTrait = local("PodTrait");
	let k = local("k");
	let v = local("v");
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
			Doc("maxSkew") => usage("Describe the degree to which Pods may be unevenly distributed"),
			"maxSkew" => int_type(),
			Doc("topologyKey") => usage("Specify the key of node labels"),
			"topologyKey" => string_type(),
			Doc("whenUnsatisfiable") => usage("Indicate how to deal with a Pod if it doesn't satisfy the spread constraint"),
			"whenUnsatisfiable" => one_of!("ScheduleAnyway").default("DoNotSchedule"),
			Doc("labelSelector") => usage("labelSelector to find matching Pods"),
			"labelSelector" => labelSelector.clone(),
			Doc(optional("minDomains")) => usage("Indicate a minimum number of eligible domains"),
			optional("minDomains") => int_type(),
			Doc(optional("matchLabelKeys")) => usage("A list of pod label keys to select the pods over which spreading will be calculated"),
			optional("matchLabelKeys") => list_type(string_type()),
			Doc(optional("nodeAffinityPolicy")) => usage("Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew"),
			optional("nodeAffinityPolicy") => one_of!("Ignore").default("Honor"),
			Doc(optional("nodeTaintsPolicy")) => usage("Indicate how we will treat node taints when calculating pod topology spread skew"),
			optional("nodeTaintsPolicy") => one_of!("Ignore").default("Honor"),
		})),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				"template" => obj! {
					"spec" => obj! {
						"topologySpreadConstraints" => arr![
							each(For("v", p("constraints")), obj! {
								"maxSkew" => v.get("maxSkew"),
								"topologyKey" => v.get("topologyKey"),
								"whenUnsatisfiable" => v.get("whenUnsatisfiable"),
								"labelSelector" => v.get("labelSelector"),
								clauses!(For("k", arr![
									"nodeAffinityPolicy",
									"nodeTaintsPolicy",
									"minDomains",
									"matchLabelKeys",
								]), If(at(v.clone(), k.clone()).is_set())) => obj! {
									key(k.clone()) => at(v.clone(), k.clone()),
								},
							}),
						],
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
