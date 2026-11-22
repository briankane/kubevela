"""scaler, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"scaler",
	{
		"description": "Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		"podDisruptive": False,
		"appliesTo": [
			"deployments.apps",
			"statefulsets.apps",
		],
		"params": decl({
			"replicas": integer().describe("Specify the number of workload").default(1),
		}),
		Doc("patch"): "+patchStrategy=retainKeys",
		"patch": {
			"spec": {
				"replicas": p.replicas,
			},
		},
	},
))
