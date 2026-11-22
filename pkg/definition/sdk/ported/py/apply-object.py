"""apply-object, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, object_type, or_, param_of, param_refs, raw_param)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import KubeApply, KubeApplyParams

p = param_refs()
ctx = context()

print(define_workflow_step(
	"apply-object",
	imports=["vela/kube"],
	description="Apply raw kubernetes objects for your workflow steps",
	category="Resource Management",
	params=decl({
		"value": param_of(object_type).describe("Specify Kubernetes native resource object to be applied"),
		"cluster": string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	}),
	run={
		"apply": call(KubeApply, KubeApplyParams(
			value=p.value,
			cluster=p.cluster,
		)),
	},
))
