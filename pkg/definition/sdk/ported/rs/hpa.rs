// hpa, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// hpa publishes hpa.
pub fn hpa() -> String {
	Def {
		kind: "trait",
		name: "hpa",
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
			// A metric target: a percentage of the request, or a direct value.
			"#Target" => obj! {
				"#type" => cue("\"Utilization\" | \"AverageValue\""),
				"#value" => cue("_"),
				"type" => cue("#type"),
				If(eq(cue("#type"), "Utilization")) => obj! {
					"averageUtilization" => cue("#value"),
				},
				If(eq(cue("#type"), "AverageValue")) => obj! {
					"averageValue" => cue("#value"),
				},
			},
			Let("Autoscaler") => all!(cue("definition.#Trait"), obj! {
				"appliesTo" => arr![
					"deployments.apps",
					"statefulsets.apps",
				],
				"params" => cue("#ScaleParams"),
			}),
		}),
		spec: all!(cue("Autoscaler"), obj! {
			"description" => "Configure k8s HPA for Deployment or Statefulsets",
			"podDisruptive" => false,
			"params" => decl(obj! {
				"cpu" => t::cue(r#"{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify the value of CPU utilization or averageValue
	value: *50 | int
}"#),
				"mem" => t::cue(r#"{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify  the value of MEM utilization or averageValue
	value: *50 | int
}"#).optional(),
				"podCustomMetrics" => t::cue(r#"[...{
	// +usage=Specify name of custom metrics
	name: string
	// +usage=Specify target value of custom metrics
	value: string
}]"#).describe("Specify custom metrics of pod type").optional(),
			}),
			"outputs" => obj! {
				"hpa" => obj! {
					"resource" => obj! {
						"apiVersion" => cue("[if context.clusterVersion.minor < 23 {\"autoscaling/v2beta2\"}, \"autoscaling/v2\"][0]"),
						"kind" => "HorizontalPodAutoscaler",
						"metadata" => obj! {
							"name" => ctx().get("name"),
						},
						"spec" => all!(all!(cue("#ScaleSpec"), obj! {
							"#params" => cue("params"),
						}), obj! {
							"metrics" => cue(r#"[
	{
		type: "Resource"
		resource: {
			name: "cpu"
			target: #Target & {#type: params.cpu.value.type, #value: params.cpu.value.value}
		}
	},
	if params.mem.value != _|_ {
		{
			type: "Resource"
			resource: {
				name: "memory"
				target: #Target & {#type: params.mem.value.type, #value: params.mem.value.value}
			}
		}
	},
	if params.podCustomMetrics.value != _|_ for m in params.podCustomMetrics.value {
		type: "Pods"
		pods: {
			metric: name: m.name
			target: {
				type:         "AverageValue"
				averageValue: m.value
			}
		}
	},
]"#),
						}),
					},
				},
			},
		}),
		..Default::default()
	}
	.publish()
}
