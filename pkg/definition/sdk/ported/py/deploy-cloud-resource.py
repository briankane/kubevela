"""deploy-cloud-resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, params_schema, raw_param, string_type,
                                     workflow_step_schema)
from vela_definitions.roles import define_workflow_step

p = param_refs()
ctx = context()

print(define_workflow_step(
	"deploy-cloud-resource",
	imports=["vela/op"],
	helpers={
		# The env-binding policy and env a cloud resource is delivered through.
		"#EnvBindingParams": all_of(params_schema, {
			"policy": {
				"type": string_type,
				"default": "",
				"description": "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used",
			},
			"env": {
				"type": string_type,
				"required": True,
				"description": "Declare the name of the env in policy",
			},
		}),
		# The Application the step runs in.
		"#ThisApp": cue(r'''{
	namespace: context.namespace
	name:      context.name
	...
}'''),
		Let("CloudResourceStep"): all_of(workflow_step_schema, {
			"category": "Application Delivery",
			"scope": "Application",
			"params": cue("#EnvBindingParams"),
		}),
	},
	with_=[cue("CloudResourceStep")],
	description="Deploy cloud resource and deliver secret to multi clusters.",
	# Declared here so run can read it: a reference resolves lexically.
	params=cue("#EnvBindingParams"),
	run={
		"app": all_of(cue("op.#DeployCloudResource"), cue("#ThisApp"), {
			"env": p.env,
			"policy": p.policy,
		}),
	},
))
