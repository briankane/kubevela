"""cpuscaler, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, call, context, cue, decl,
                                     def_, each, eq, int_type, local, ne, not_, open_, or_, param_refs, params_schema,
                                     raw_param, string_type, trait_schema)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
scaleParams = def_("ScaleParams")
scaleSpec = def_("ScaleSpec")
params = def_("params")
autoscaler = local("Autoscaler")
params_ = local("params")

print(define_trait(
	"cpuscaler",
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
		Let("Autoscaler"): all_of(trait_schema, {
			"appliesTo": [
				"deployments.apps",
				"statefulsets.apps",
			],
			"params": scaleParams,
		}),
	},
	with_=[autoscaler],
	description="Automatically scale the component based on CPU usage.",
	params=decl({
		"cpuUtil": integer().describe("Specify the average CPU utilization, for example, 50 means the CPU usage is 50%").default(50),
	}),
	outputs={
		"cpuscaler": {
			"resource": {
				"apiVersion": "autoscaling/v1",
				"kind": "HorizontalPodAutoscaler",
				"metadata": {
					"name": ctx.name,
				},
				"spec": all_of(all_of(scaleSpec, {
					params: params_,
				}), {
					"targetCPUUtilizationPercentage": p.cpuUtil,
				}),
			},
		},
	},
))
