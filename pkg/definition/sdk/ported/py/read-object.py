"""read-object, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (call, context, decl, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import KubeRead, KubeReadParams

p = param_refs()
ctx = context()

print(define_workflow_step(
	"read-object",
	imports=["vela/kube"],
	description="Read Kubernetes objects from cluster for your workflow steps",
	params=decl({
		"apiVersion": string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
		"kind": string().describe("Specify the kind of the object, defaults to Application").default("Application"),
		"name": string().describe("Specify the name of the object"),
		"namespace": string().describe("The namespace of the resource you want to read").default("default"),
		"cluster": string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	}),
	category="Resource Management",
	run={
		"output": call(KubeRead, KubeReadParams(
			cluster=p.cluster,
			value={
				"apiVersion": p.apiVersion,
				"kind": p.kind,
				"metadata": {
					"name": p.name,
					"namespace": p.namespace,
				},
			},
		)),
	},
))
