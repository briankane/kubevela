"""list-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"list-config",
	all_of(cue("ConfigStep"), {
		"description": "List the configs of a template, Config-backed and legacy, each once",
		"params": decl({
			"template": string().describe("Specify the template of the config."),
			"namespace": raw_param("#ConfigNamespace"),
		}),
		"run": {
			"output": cue(r'''config.#ListConfig & {
	$params: {
		template:  params.template.value
		namespace: params.namespace.value
	}
}'''),
		},
	}),
	imports=["vela/config"],
	prelude=r'''// A default read from the context is not concrete when the schema is
// published, so required keeps the parameter listed as required there.
#ConfigNamespace: definition.#Parameter & {type: string, default: context.namespace, required: true, description: "Specify the namespace of the config."}

let ConfigStep = definition.#WorkflowStep & {category: "Config Management"}
''',
))
