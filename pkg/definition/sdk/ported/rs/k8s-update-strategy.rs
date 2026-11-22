// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// k8s_update_strategy publishes k8s-update-strategy.
pub fn k8s_update_strategy() -> String {
	let rolling = def("Rolling");
	let rolling_ = local("rolling");
	let s = local("s");
	let target = local("target");
	TraitDefinition {
		name: "k8s-update-strategy",
		helpers: Some(obj! {
			// The rolling update bounds, each defaulted when left out.
			rolling => obj! {
				"maxSurge" => string_type().default("25%"),
				"maxUnavailable" => string_type().default("25%"),
				"partition" => int_type().default(0),
			},
		}.into_value()),
		more: obj! {
			Let("s") => p("strategy"),
			Let("target") => p("targetKind"),
			Let("rolling") => all!(rolling.clone(), obj! {
				If(s.get("rollingStrategy").is_set()) => obj! {
					embed() => s.get("rollingStrategy"),
				},
			}),
		},
		description: "Set k8s update strategy for Deployment/DaemonSet/StatefulSet".into(),
		alias: "".into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
		].into(),
		conflicts_with: arr![].into(),
		workload_ref_path: "".into(),
		params: decl(obj! {
			"targetAPIVersion" => t::string().describe("Specify the apiVersion of target").default("apps/v1"),
			"targetKind" => t::one_of(&["Deployment", "StatefulSet", "DaemonSet"]).describe("Specify the kind of target").default("Deployment"),
			"strategy" => param_of(obj! {
			Doc("type") => usage("Specify the strategy type"),
			"type" => one_of!("Recreate", "OnDelete").default("RollingUpdate"),
			Doc(optional("rollingStrategy")) => usage("Specify the parameters of rollong update strategy"),
			optional("rollingStrategy") => rolling.clone(),
		}).describe("Specify the strategy of update"),
		}).into(),
		patch: obj! {
			"spec" => obj! {
				If(and(eq(target.clone(), "Deployment"), ne(s.get("type"), "OnDelete"))) => obj! {
					Doc("strategy") => patch_strategy("retainKeys"),
					"strategy" => obj! {
						"type" => s.get("type"),
						If(eq(s.get("type"), "RollingUpdate")) => obj! {
							"rollingUpdate" => obj! {
								"maxSurge" => rolling_.get("maxSurge"),
								"maxUnavailable" => rolling_.get("maxUnavailable"),
							},
						},
					},
				},
				If(and(eq(target.clone(), "StatefulSet"), ne(s.get("type"), "Recreate"))) => obj! {
					Doc("updateStrategy") => patch_strategy("retainKeys"),
					"updateStrategy" => obj! {
						"type" => s.get("type"),
						If(eq(s.get("type"), "RollingUpdate")) => obj! {
							"rollingUpdate" => obj! {
								"partition" => rolling_.get("partition"),
							},
						},
					},
				},
				If(and(eq(target.clone(), "DaemonSet"), ne(s.get("type"), "Recreate"))) => obj! {
					Doc("updateStrategy") => patch_strategy("retainKeys"),
					"updateStrategy" => obj! {
						"type" => s.get("type"),
						If(eq(s.get("type"), "RollingUpdate")) => obj! {
							"rollingUpdate" => obj! {
								"maxSurge" => rolling_.get("maxSurge"),
								"maxUnavailable" => rolling_.get("maxUnavailable"),
							},
						},
					},
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
