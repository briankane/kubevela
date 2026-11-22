// cpuscaler, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// cpuscaler publishes cpuscaler.
pub fn cpuscaler() -> String {
	Def {
		kind: "trait",
		name: "cpuscaler",
		helpers: Some(obj! {
			// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
			"#ScaleParams" => all!(cue("definition.#Params"), obj! {
				"min" => obj! {
					"type" => cue("int"),
					"default" => 1,
					"description" => "Specify the minimal number of replicas to which the autoscaler can scale down",
				},
				"max" => obj! {
					"type" => cue("int"),
					"default" => 10,
					"description" => "Specify the maximum number of of replicas to which the autoscaler can scale up",
				},
				"targetAPIVersion" => obj! {
					"type" => cue("string"),
					"default" => "apps/v1",
					"description" => "Specify the apiVersion of scale target",
				},
				"targetKind" => obj! {
					"type" => cue("string"),
					"default" => "Deployment",
					"description" => "Specify the kind of scale target",
				},
			}),
			// The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
			"#ScaleSpec" => cue(r#"{
	#params: _
	scaleTargetRef: {
		apiVersion: #params.targetAPIVersion.value
		kind:       #params.targetKind.value
		name:       context.name
	}
	minReplicas: #params.min.value
	maxReplicas: #params.max.value
	...
}"#),
			Let("Autoscaler") => all!(cue("definition.#Trait"), obj! {
				"appliesTo" => arr![
					"deployments.apps",
					"statefulsets.apps",
				],
				"params" => cue("#ScaleParams"),
			}),
		}),
		spec: all!(cue("Autoscaler"), obj! {
			"description" => "Automatically scale the component based on CPU usage.",
			"params" => decl(obj! {
				"cpuUtil" => t::int().describe("Specify the average CPU utilization, for example, 50 means the CPU usage is 50%").default(50),
			}),
			"outputs" => obj! {
				"cpuscaler" => obj! {
					"resource" => obj! {
						"apiVersion" => "autoscaling/v1",
						"kind" => "HorizontalPodAutoscaler",
						"metadata" => obj! {
							"name" => ctx().get("name"),
						},
						"spec" => all!(all!(cue("#ScaleSpec"), obj! {
							"#params" => cue("params"),
						}), obj! {
							"targetCPUUtilizationPercentage" => p("cpuUtil"),
						}),
					},
				},
			},
		}),
		..Default::default()
	}
	.publish()
}
