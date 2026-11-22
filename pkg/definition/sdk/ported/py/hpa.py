"""hpa, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"hpa",
	all_of(cue("Autoscaler"), {
		"description": "Configure k8s HPA for Deployment or Statefulsets",
		"podDisruptive": False,
		"params": decl({
			"cpu": cue_type(r'''{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify the value of CPU utilization or averageValue
	value: *50 | int
}'''),
			"mem": cue_type(r'''{
	// +usage=Specify resource metrics in terms of percentage("Utilization") or direct value("AverageValue")
	type: *"Utilization" | "AverageValue"
	// +usage=Specify  the value of MEM utilization or averageValue
	value: *50 | int
}''').optional(),
			"podCustomMetrics": cue_type(r'''[...{
	// +usage=Specify name of custom metrics
	name: string
	// +usage=Specify target value of custom metrics
	value: string
}]''').describe("Specify custom metrics of pod type").optional(),
		}),
		"outputs": {
			"hpa": {
				"resource": {
					"apiVersion": cue("[if context.clusterVersion.minor \u003c 23 {\"autoscaling/v2beta2\"}, \"autoscaling/v2\"][0]"),
					"kind": "HorizontalPodAutoscaler",
					"metadata": {
						"name": ctx.name,
					},
					"spec": all_of(all_of(cue("#ScaleSpec"), {
						"#params": cue("params"),
					}), {
						"metrics": cue(r'''[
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
]'''),
					}),
				},
			},
		},
	}),
	helpers={
		# The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
		"#ScaleParams": all_of(cue("definition.#Params"), {
			"min": {
				"type": cue("int"),
				"default": 1,
				"description": "Specify the minimal number of replicas to which the autoscaler can scale down",
			},
			"max": {
				"type": cue("int"),
				"default": 10,
				"description": "Specify the maximum number of of replicas to which the autoscaler can scale up",
			},
			"targetAPIVersion": {
				"type": cue("string"),
				"default": "apps/v1",
				"description": "Specify the apiVersion of scale target",
			},
			"targetKind": {
				"type": cue("string"),
				"default": "Deployment",
				"description": "Specify the kind of scale target",
			},
		}),
		# The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
		"#ScaleSpec": cue(r'''{
	#params: _
	scaleTargetRef: {
		apiVersion: #params.targetAPIVersion.value
		kind:       #params.targetKind.value
		name:       context.name
	}
	minReplicas: #params.min.value
	maxReplicas: #params.max.value
	...
}'''),
		# A metric target: a percentage of the request, or a direct value.
		"#Target": {
			"#type": cue("\"Utilization\" | \"AverageValue\""),
			"#value": cue("_"),
			"type": cue("#type"),
			If(eq(cue("#type"), "Utilization")): {
				"averageUtilization": cue("#value"),
			},
			If(eq(cue("#type"), "AverageValue")): {
				"averageValue": cue("#value"),
			},
		},
		Let("Autoscaler"): all_of(cue("definition.#Trait"), {
			"appliesTo": [
				"deployments.apps",
				"statefulsets.apps",
			],
			"params": cue("#ScaleParams"),
		}),
	},
))
