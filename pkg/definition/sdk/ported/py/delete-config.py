"""delete-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"delete-config",
	all_of(cue("ConfigStep"), {
		"description": "Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs",
		"params": cue("#ConfigParams"),
		"run": {
			"deploy": cue("config.#DeleteConfig \u0026 {$params: #ConfigRef \u0026 {#params: params}}"),
		},
	}),
	imports=["vela/config"],
	prelude=r'''#ConfigName: definition.#Parameter & {type: string, required: true, description: "Specify the name of the config."}

// A default read from the context is not concrete when the schema is
// published, so required keeps the parameter listed as required there.
#ConfigNamespace: definition.#Parameter & {type: string, default: context.namespace, required: true, description: "Specify the namespace of the config."}

// The parameters naming one config.
#ConfigParams: definition.#Params & {
	name:      #ConfigName
	namespace: #ConfigNamespace
}

// The $params naming one config, from a step's params.
#ConfigRef: {
	#params:   _
	name:      #params.name.value
	namespace: #params.namespace.value
	...
}

let ConfigStep = definition.#WorkflowStep & {category: "Config Management"}
''',
))
