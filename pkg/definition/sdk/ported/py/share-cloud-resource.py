"""share-cloud-resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"share-cloud-resource",
	all_of(cue("CloudResourceStep"), {
		"description": "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.",
		"params": decl({
			"placements": cue_type(r'''[...{
	namespace?: string
	cluster?:   string
}]''').describe("Declare the location to bind"),
		}),
		"run": {
			"app": cue(r'''op.#ShareCloudResource & #ThisApp & {
	env:        params.env.value
	policy:     params.policy.value
	placements: params.placements.value
}'''),
		},
	}),
	imports=["vela/op"],
	prelude=r'''// The env-binding policy and env a cloud resource is delivered through.
#EnvBindingParams: definition.#Params & {
	policy: {type: string, default: "", description: "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used"}
	env: {type: string, required: true, description: "Declare the name of the env in policy"}
}

// The Application the step runs in.
#ThisApp: {
	namespace: context.namespace
	name:      context.name
	...
}

let CloudResourceStep = definition.#WorkflowStep & {
	category: "Application Delivery"
	scope:    "Application"
	params:   #EnvBindingParams
}
''',
))
