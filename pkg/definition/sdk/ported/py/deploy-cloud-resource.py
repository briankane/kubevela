"""deploy-cloud-resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"deploy-cloud-resource",
	all_of(cue("CloudResourceStep"), {
		"description": "Deploy cloud resource and deliver secret to multi clusters.",
		"params": cue("#EnvBindingParams"),
		"run": {
			"app": cue(r'''op.#DeployCloudResource & #ThisApp & {
	env:    params.env.value
	policy: params.policy.value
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
