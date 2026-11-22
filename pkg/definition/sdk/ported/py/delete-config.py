"""delete-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (Let, all_of, any_type, context, def_, local, open_, param_refs, parameter_schema,
                                     params_schema, string_type, workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import ConfigDeleteConfig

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
	"delete-config",
	imports=["vela/config"],
	helpers={
		configName: parameter_schema.with_({
			"type": string_type,
			"required": True,
			"description": "Specify the name of the config.",
		}),
		# A default read from the context is not concrete when the schema is
		# published, so required keeps the parameter listed as required there.
		configNamespace: parameter_schema.with_({
			"type": string_type,
			"default": ctx.namespace,
			"required": True,
			"description": "Specify the namespace of the config.",
		}),
		# The parameters naming one config.
		configParams: params_schema.with_({
			"name": configName,
			"namespace": configNamespace,
		}),
		# The $params naming one config, from a step's params.
		configRef: open_({
			params: any_type,
			"name": params.name.value,
			"namespace": params.namespace.value,
		}),
		Let("ConfigStep"): workflow_step_schema.with_({
			"category": "Config Management",
		}),
	},
	with_=[configStep],
	description="Delete a config: the Config, and with it its Secret and outputs, or the legacy Secret and its outputs",
	params=configParams,
	run={
		"deploy": all_of(ConfigDeleteConfig, {
			"$params": configRef.with_({
				params: params_,
			}),
		}),
	},
))
