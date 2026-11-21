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
			"output": all_of(cue("config.#ListConfig"), {
				"$params": {
					"template": p.template,
					"namespace": p.namespace,
				},
			}),
		},
	}),
	imports=["vela/config"],
	prelude={
		# A default read from the context is not concrete when the schema is
		# published, so required keeps the parameter listed as required there.
		"#ConfigNamespace": all_of(cue("definition.#Parameter"), {
			"type": cue("string"),
			"default": ctx.namespace,
			"required": True,
			"description": "Specify the namespace of the config.",
		}),
		Let("ConfigStep"): all_of(cue("definition.#WorkflowStep"), {
			"category": "Config Management",
		}),
	},
))
