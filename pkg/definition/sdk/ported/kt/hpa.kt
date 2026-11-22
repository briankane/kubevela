// hpa, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** hpa publishes hpa. */
fun hpa(): String = define(
	kind = "trait",
	name = "hpa",
	helpers = obj(
		// The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
		"#ScaleParams" to all(cue("definition.#Params"), obj(
			"min" to obj(
				"type" to cue("int"),
				"default" to 1,
				"description" to "Specify the minimal number of replicas to which the autoscaler can scale down",
			),
			"max" to obj(
				"type" to cue("int"),
				"default" to 10,
				"description" to "Specify the maximum number of of replicas to which the autoscaler can scale up",
			),
			"targetAPIVersion" to obj(
				"type" to cue("string"),
				"default" to "apps/v1",
				"description" to "Specify the apiVersion of scale target",
			),
			"targetKind" to obj(
				"type" to cue("string"),
				"default" to "Deployment",
				"description" to "Specify the kind of scale target",
			),
		)),
		// The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
		"#ScaleSpec" to cue("""{
	#params: _
	scaleTargetRef: {
		apiVersion: #params.targetAPIVersion.value
		kind:       #params.targetKind.value
		name:       context.name
	}
	minReplicas: #params.min.value
	maxReplicas: #params.max.value
	...
}"""),
		// A metric target: a percentage of the request, or a direct value.
		"#Target" to obj(
			"#type" to cue("\"Utilization\" | \"AverageValue\""),
			"#value" to cue("_"),
			"type" to cue("#type"),
			If(eq(cue("#type"), "Utilization")) to obj(
				"averageUtilization" to cue("#value"),
			),
			If(eq(cue("#type"), "AverageValue")) to obj(
				"averageValue" to cue("#value"),
			),
		),
		Let("Autoscaler") to all(cue("definition.#Trait"), obj(
			"appliesTo" to arr(
				"deployments.apps",
				"statefulsets.apps",
			),
			"params" to cue("#ScaleParams"),
		)),
	),
	spec = all(cue("Autoscaler"), obj(
		"description" to "Configure k8s HPA for Deployment or Statefulsets",
		"podDisruptive" to false,
		"params" to decl(obj(
			"cpu" to t.cue("""{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify the value of CPU utilization or averageValue
	value: *50 | int
}"""),
			"mem" to t.cue("""{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify  the value of MEM utilization or averageValue
	value: *50 | int
}""").optional(),
			"podCustomMetrics" to t.cue("""[...{
	// +usage=Specify name of custom metrics
	name: string
	// +usage=Specify target value of custom metrics
	value: string
}]""").describe("Specify custom metrics of pod type").optional(),
		)),
		"outputs" to obj(
			"hpa" to obj(
				"resource" to obj(
					"apiVersion" to cue("[if context.clusterVersion.minor < 23 {\"autoscaling/v2beta2\"}, \"autoscaling/v2\"][0]"),
					"kind" to "HorizontalPodAutoscaler",
					"metadata" to obj(
						"name" to ctx["name"],
					),
					"spec" to all(all(cue("#ScaleSpec"), obj(
						"#params" to cue("params"),
					)), obj(
						"metrics" to cue("""[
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
]"""),
					)),
				),
			),
		),
	)),
)
