"""apply-object, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (call, context, decl, object_type, param_of, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import KubeApply, KubeApplyParams

p = param_refs()
ctx = context()

print(define_workflow_step(
	"apply-object",
	imports=["vela/kube"],
	description="Apply raw kubernetes objects for your workflow steps",
	params=decl({
		"value": param_of(object_type).describe("Specify Kubernetes native resource object to be applied"),
		"cluster": string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	}),
	category="Resource Management",
	run={
		"apply": call(KubeApply, KubeApplyParams(
			cluster=p.cluster,
			value=p.value,
		)),
	},
))
