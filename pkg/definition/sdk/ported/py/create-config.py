"""create-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, call, context, cue, decl,
                                     def_, each, eq, local, ne, not_, object_type, open_, or_, param_refs,
                                     parameter_schema, params_schema, raw_param, string_type, workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import ConfigCreateConfig

p = param_refs()
ctx = context()
configName = def_("ConfigName")
configNamespace = def_("ConfigNamespace")
configParams = def_("ConfigParams")
configRef = def_("ConfigRef")
params = def_("params")
configStep = local("ConfigStep")
params_ = local("params")

print(define_workflow_step(
	"create-config",
	imports=["vela/config"],
	helpers={
		configName: all_of(parameter_schema, {
			"type": string_type,
			"required": True,
			"description": "Specify the name of the config.",
		}),
		# A default read from the context is not concrete when the schema is
		# published, so required keeps the parameter listed as required there.
		configNamespace: all_of(parameter_schema, {
			"type": string_type,
			"default": ctx.namespace,
			"required": True,
			"description": "Specify the namespace of the config.",
		}),
		# The parameters naming one config.
		configParams: all_of(params_schema, {
			"name": configName,
			"namespace": configNamespace,
		}),
		# The $params naming one config, from a step's params.
		configRef: open_({
			params: any_type,
			"name": params.name.value,
			"namespace": params.namespace.value,
		}),
		Let("ConfigStep"): all_of(workflow_step_schema, {
			"category": "Config Management",
		}),
	},
	with_=[configStep],
	description="Create or update a config: a Config the Config controller renders into its Secret, written through the application and garbage-collected with it (a legacy Secret where the cluster does not serve the Config kind)",
	params=all_of(configParams, {
		"template": {
			"type": string_type,
			"description": "Specify the template of the config.",
		},
		"config": {
			"type": object_type,
			"required": True,
			"description": "Specify the content of the config.",
		},
	}),
	run={
		"deploy": all_of(ConfigCreateConfig, {
			"$params": all_of(configRef, {
				params: params_,
				If(p.template.is_set()): {
					"template": p.template,
				},
				"config": p.config,
			}),
		}),
	},
))
