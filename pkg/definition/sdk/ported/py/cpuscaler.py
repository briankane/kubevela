"""cpuscaler, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"cpuscaler",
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
		Let("Autoscaler"): all_of(cue("definition.#Trait"), {
			"appliesTo": [
				"deployments.apps",
				"statefulsets.apps",
			],
			"params": cue("#ScaleParams"),
		}),
	},
	with_=[cue("Autoscaler")],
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
				"spec": all_of(all_of(cue("#ScaleSpec"), {
					"#params": cue("params"),
				}), {
					"targetCPUUtilizationPercentage": p.cpuUtil,
				}),
			},
		},
	},
))
