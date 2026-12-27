"""share-cloud-resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (Let, context, decl, def_, list_type, local, open_, optional, param_of, param_refs,
                                     params_schema, string_type, workflow_step_schema)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import OpShareCloudResource

p = param_refs()
ctx = context()
envBindingParams = def_("EnvBindingParams")
thisApp = def_("ThisApp")
cloudResourceStep = local("CloudResourceStep")

print(define_workflow_step(
	"share-cloud-resource",
	imports=["vela/op"],
	helpers={
		# The env-binding policy and env a cloud resource is delivered through.
		envBindingParams: params_schema.with_({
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
		thisApp: open_({
			"namespace": ctx.namespace,
			"name": ctx.name,
		}),
		Let("CloudResourceStep"): workflow_step_schema.with_({
			"category": "Application Delivery",
			"scope": "Application",
			"params": envBindingParams,
		}),
	},
	with_=[cloudResourceStep],
	description="Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.",
	params=decl({
		"placements": param_of(list_type({
	optional("namespace"): string_type,
	optional("cluster"): string_type,
})).describe("Declare the location to bind"),
	}),
	idempotent=True,
	run={
		"app": OpShareCloudResource.with_(thisApp, {
			"env": p.env,
			"policy": p.policy,
			"placements": p.placements,
		}),
	},
))
