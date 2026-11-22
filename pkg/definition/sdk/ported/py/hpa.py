"""hpa, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, call, clauses, context,
                                     cue, decl, def_, each, enum_type, eq, first_of, int_type, list_type, local, lt, ne,
                                     not_, one_of, open_, or_, param_of, param_refs, params_schema, raw_param,
                                     string_type, trait_schema, usage)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
scaleParams = def_("ScaleParams")
scaleSpec = def_("ScaleSpec")
target = def_("Target")
params = def_("params")
type = def_("type")
value = def_("value")
autoscaler = local("Autoscaler")
m = local("m")
params_ = local("params")

print(define_trait(
	"hpa",
	helpers={
		# The replica bounds and scale target every HorizontalPodAutoscaler trait takes.
		scaleParams: all_of(params_schema, {
			"min": {
				"type": int_type,
				"default": 1,
				"description": "Specify the minimal number of replicas to which the autoscaler can scale down",
			},
			"max": {
				"type": int_type,
				"default": 10,
				"description": "Specify the maximum number of of replicas to which the autoscaler can scale up",
			},
			"targetAPIVersion": {
				"type": string_type,
				"default": "apps/v1",
				"description": "Specify the apiVersion of scale target",
			},
			"targetKind": {
				"type": string_type,
				"default": "Deployment",
				"description": "Specify the kind of scale target",
			},
		}),
		# The spec fields of a HorizontalPodAutoscaler set from #ScaleParams.
		scaleSpec: open_({
			params: any_type,
			"scaleTargetRef": {
				"apiVersion": params.targetAPIVersion.value,
				"kind": params.targetKind.value,
				"name": ctx.name,
			},
			"minReplicas": params.min.value,
			"maxReplicas": params.max.value,
		}),
		# A metric target: a percentage of the request, or a direct value.
		target: {
			type: enum_type("Utilization", "AverageValue"),
			value: any_type,
			"type": type,
			If(eq(type, "Utilization")): {
				"averageUtilization": value,
			},
			If(eq(type, "AverageValue")): {
				"averageValue": value,
			},
		},
		Let("Autoscaler"): all_of(trait_schema, {
			"appliesTo": [
				"deployments.apps",
				"statefulsets.apps",
			],
			"params": scaleParams,
		}),
	},
	with_=[autoscaler],
	description="Configure k8s HPA for Deployment or Statefulsets",
	podDisruptive=False,
	params=decl({
		"cpu": param_of({
	Doc("type"): usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
	"type": one_of("AverageValue").default("Utilization"),
	Doc("value"): usage("Specify the value of CPU utilization or averageValue"),
	"value": int_type.default(50),
}),
		"mem": param_of({
	Doc("type"): usage("Specify resource metrics in terms of percentage(\"Utilization\") or direct value(\"AverageValue\")"),
	"type": one_of("AverageValue").default("Utilization"),
	Doc("value"): usage("Specify  the value of MEM utilization or averageValue"),
	"value": int_type.default(50),
}).optional(),
		"podCustomMetrics": param_of(list_type({
	Doc("name"): usage("Specify name of custom metrics"),
	"name": string_type,
	Doc("value"): usage("Specify target value of custom metrics"),
	"value": string_type,
})).describe("Specify custom metrics of pod type").optional(),
	}),
	outputs={
		"hpa": {
			"resource": {
				"apiVersion": first_of(each(If(lt(ctx.clusterVersion.minor, 23)), "autoscaling/v2beta2"), "autoscaling/v2"),
				"kind": "HorizontalPodAutoscaler",
				"metadata": {
					"name": ctx.name,
				},
				"spec": all_of(all_of(scaleSpec, {
					params: params_,
				}), {
					"metrics": [
						{
							"type": "Resource",
							"resource": {
								"name": "cpu",
								"target": all_of(target, {
									type: p.cpu.type,
									value: p.cpu.value,
								}),
							},
						},
						each(If(p.mem.is_set()), {
							"type": "Resource",
							"resource": {
								"name": "memory",
								"target": all_of(target, {
									type: p.mem.type,
									value: p.mem.value,
								}),
							},
						}),
						each(clauses(If(p.podCustomMetrics.is_set()), For("m", p.podCustomMetrics)), {
							"type": "Pods",
							"pods": {
								"metric": {
									"name": m.name,
								},
								"target": {
									"type": "AverageValue",
									"averageValue": m.value,
								},
							},
						}),
					],
				}),
			},
		},
	},
))
