"""read-object, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"read-object",
	{
		"description": "Read Kubernetes objects from cluster for your workflow steps",
		"category": "Resource Management",
		"params": decl({
			"apiVersion": string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
			"kind": string().describe("Specify the kind of the object, defaults to Application").default("Application"),
			"name": string().describe("Specify the name of the object"),
			"namespace": string().describe("The namespace of the resource you want to read").default("default"),
			"cluster": string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		}),
		"run": {
			"output": cue(r'''kube.#Read & {
	$params: {
		cluster: params.cluster.value
		value: {
			apiVersion: params.apiVersion.value
			kind:       params.kind.value
			metadata: {
				name:      params.name.value
				namespace: params.namespace.value
			}
		}
	}
}'''),
		},
	},
	imports=["vela/kube"],
))
