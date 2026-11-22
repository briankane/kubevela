"""scaler, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import integer
from vela_definitions.define import (context, decl, marked, param_refs)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"scaler",
	more={
		"patch": marked({
			"spec": {
				"replicas": p.replicas,
			},
		}).patch_strategy("retainKeys"),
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
))
