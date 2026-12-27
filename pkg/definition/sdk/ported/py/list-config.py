"""list-config, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (Let, call, context, decl, def_, local, param_refs, parameter_schema, string_type,
                                     workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import ConfigListConfig, ConfigListConfigParams

p = param_refs()
ctx = context()
configNamespace = def_("ConfigNamespace")
configStep = local("ConfigStep")

print(define_workflow_step(
	"list-config",
	imports=["vela/config"],
	helpers={
		# A default read from the context is not concrete when the schema is
		# published, so required keeps the parameter listed as required there.
		configNamespace: parameter_schema.with_({
			"type": string_type,
			"default": ctx.namespace,
			"required": True,
			"description": "Specify the namespace of the config.",
		}),
		Let("ConfigStep"): workflow_step_schema.with_({
			"category": "Config Management",
		}),
	},
	with_=[configStep],
	description="List the configs of a template, Config-backed and legacy, each once",
	params=decl({
		"template": string().describe("Specify the template of the config."),
		"namespace": configNamespace,
	}),
	idempotent=True,
	run={
		"output": call(ConfigListConfig, ConfigListConfigParams(
			template=p.template,
			namespace=p.namespace,
		)),
	},
))
