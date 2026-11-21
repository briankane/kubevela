"""create-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"create-config",
	all_of(cue("ConfigStep"), {
		"description": "Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
		"params": cue(r'''#ConfigParams & {
	template: {type: string, description: "Specify the template of the config."}
	config: {type: {...}, required: true, description: "Specify the content of the config."}
}'''),
		"run": {
			"deploy": cue(r'''config.#CreateConfig & {
	$params: #ConfigRef & {
		#params: params
		if params.template.value != _|_ {
			template: params.template.value
		}
		config: params.config.value
	}
}'''),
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
