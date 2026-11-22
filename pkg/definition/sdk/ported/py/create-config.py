"""create-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_workflow_step

p = param_refs()
ctx = context()

print(define_workflow_step(
	"create-config",
	imports=["vela/config"],
	helpers={
		"#ConfigName": all_of(cue("definition.#Parameter"), {
			"type": cue("string"),
			"required": True,
			"description": "Specify the name of the config.",
		}),
		# A default read from the context is not concrete when the schema is
		# published, so required keeps the parameter listed as required there.
		"#ConfigNamespace": all_of(cue("definition.#Parameter"), {
			"type": cue("string"),
			"default": ctx.namespace,
			"required": True,
			"description": "Specify the namespace of the config.",
		}),
		# The parameters naming one config.
		"#ConfigParams": all_of(cue("definition.#Params"), {
			"name": cue("#ConfigName"),
			"namespace": cue("#ConfigNamespace"),
		}),
		# The $params naming one config, from a step's params.
		"#ConfigRef": cue(r'''{
	#params:   _
	name:      #params.name.value
	namespace: #params.namespace.value
	...
}'''),
		Let("ConfigStep"): all_of(cue("definition.#WorkflowStep"), {
			"category": "Config Management",
		}),
	},
	with_=[cue("ConfigStep")],
	description="Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
	params=all_of(cue("#ConfigParams"), {
		"template": {
			"type": cue("string"),
			"description": "Specify the template of the config.",
		},
		"config": {
			"type": cue("{...}"),
			"required": True,
			"description": "Specify the content of the config.",
		},
	}),
	run={
		"deploy": all_of(cue("config.#CreateConfig"), {
			"$params": all_of(cue("#ConfigRef"), {
				"#params": cue("params"),
				If(p.template.is_set()): {
					"template": p.template,
				},
				"config": p.config,
			}),
		}),
	},
))
