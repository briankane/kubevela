"""delete-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, parameter_schema, params_schema, raw_param, string_type,
                                     workflow_step_schema)
from vela_definitions.roles import define_workflow_step

p = param_refs()
ctx = context()

print(define_workflow_step(
	"delete-config",
	imports=["vela/config"],
	helpers={
		"#ConfigName": all_of(parameter_schema, {
			"type": string_type,
			"required": True,
			"description": "Specify the name of the config.",
		}),
		# A default read from the context is not concrete when the schema is
		# published, so required keeps the parameter listed as required there.
		"#ConfigNamespace": all_of(parameter_schema, {
			"type": string_type,
			"default": ctx.namespace,
			"required": True,
			"description": "Specify the namespace of the config.",
		}),
		# The parameters naming one config.
		"#ConfigParams": all_of(params_schema, {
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
		Let("ConfigStep"): all_of(workflow_step_schema, {
			"category": "Config Management",
		}),
	},
	with_=[cue("ConfigStep")],
	description="Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs",
	params=cue("#ConfigParams"),
	run={
		"deploy": all_of(cue("config.#DeleteConfig"), {
			"$params": all_of(cue("#ConfigRef"), {
				"#params": cue("params"),
			}),
		}),
	},
))
