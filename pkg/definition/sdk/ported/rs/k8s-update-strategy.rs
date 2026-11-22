// k8s-update-strategy, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// k8s_update_strategy publishes k8s-update-strategy.
pub fn k8s_update_strategy() -> String {
	Def {
		kind: "trait",
		name: "k8s-update-strategy",
		helpers: Some(obj! {
			// The rolling update bounds, each defaulted when left out.
			"#Rolling" => obj! {
				"maxSurge" => cue("*\"25%\" | string"),
				"maxUnavailable" => cue("*\"25%\" | string"),
				"partition" => cue("*0 | int"),
			},
		}),
		spec: obj! {
			"description" => "Set k8s update strategy for Deployment/DaemonSet/StatefulSet",
			"alias" => "",
			"podDisruptive" => false,
			"appliesTo" => arr![
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
			],
			"conflictsWith" => arr![],
			"workloadRefPath" => "",
			"params" => decl(obj! {
				"targetAPIVersion" => t::string().describe("Specify the apiVersion of target").default("apps/v1"),
				"targetKind" => t::one_of(&["Deployment", "StatefulSet", "DaemonSet"]).describe("Specify the kind of target").default("Deployment"),
				"strategy" => t::cue(r#"{
	// +usage=Specify the strategy type
	type: *"RollingUpdate" | "Recreate" | "OnDelete"
	// +usage=Specify the parameters of rollong update strategy
	rollingStrategy?: #Rolling
}"#).describe("Specify the strategy of update"),
			}),
			Let("s") => p("strategy"),
			Let("target") => p("targetKind"),
			Let("rolling") => cue("#Rolling & {if s.rollingStrategy != _|_ {s.rollingStrategy}}"),
			"patch" => obj! {
				"spec" => obj! {
					If(and(eq(cue("target"), "Deployment"), ne(cue("s.type"), "OnDelete"))) => obj! {
						Doc("strategy") => "+patchStrategy=retainKeys",
						"strategy" => obj! {
							"type" => cue("s.type"),
							If(eq(cue("s.type"), "RollingUpdate")) => obj! {
								"rollingUpdate" => obj! {
									"maxSurge" => cue("rolling.maxSurge"),
									"maxUnavailable" => cue("rolling.maxUnavailable"),
								},
							},
						},
					},
					If(and(eq(cue("target"), "StatefulSet"), ne(cue("s.type"), "Recreate"))) => obj! {
						Doc("updateStrategy") => "+patchStrategy=retainKeys",
						"updateStrategy" => obj! {
							"type" => cue("s.type"),
							If(eq(cue("s.type"), "RollingUpdate")) => obj! {
								"rollingUpdate" => obj! {
									"partition" => cue("rolling.partition"),
								},
							},
						},
					},
					If(and(eq(cue("target"), "DaemonSet"), ne(cue("s.type"), "Recreate"))) => obj! {
						Doc("updateStrategy") => "+patchStrategy=retainKeys",
						"updateStrategy" => obj! {
							"type" => cue("s.type"),
							If(eq(cue("s.type"), "RollingUpdate")) => obj! {
								"rollingUpdate" => obj! {
									"maxSurge" => cue("rolling.maxSurge"),
									"maxUnavailable" => cue("rolling.maxUnavailable"),
								},
							},
						},
					},
				},
			},
		},
		..Default::default()
	}
	.publish()
}
