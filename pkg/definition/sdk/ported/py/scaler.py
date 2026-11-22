"""scaler, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"scaler",
	more={
		Doc("patch"): "+patchStrategy=retainKeys",
	},
	description="Manually scale K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	podDisruptive=False,
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
	],
	params=decl({
		"replicas": integer().describe("Specify the number of workload").default(1),
	}),
	patch={
		"spec": {
			"replicas": p.replicas,
		},
	},
))
