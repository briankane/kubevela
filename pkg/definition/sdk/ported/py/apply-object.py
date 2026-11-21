"""apply-object, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"apply-object",
	{
		"description": "Apply raw kubernetes objects for your workflow steps",
		"category": "Resource Management",
		"params": decl({
			"value": cue_type("{...}").describe("Specify Kubernetes native resource object to be applied"),
			"cluster": string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		}),
		"run": {
			"apply": all_of(cue("kube.#Apply"), {
				"$params": {
					"value": p.value,
					"cluster": p.cluster,
				},
			}),
		},
	},
	imports=["vela/kube"],
))
