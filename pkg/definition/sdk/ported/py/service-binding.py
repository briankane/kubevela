"""service-binding, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     local, map_type, ne, not_, one_of, optional, or_, param_of, param_refs, patch_key,
                                     raw_param, string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
envName = local("envName")
v = local("v")

print(define_trait(
	"service-binding",
	description="Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
	labels={
		"ui-hidden": "true",
	},
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	params=decl({
		"envMappings": param_of(map_type({
	optional("key"): string_type,
	"secret": string_type,
})).describe("The mapping of environment variables to secret"),
	}),
	patch={
		"spec": {
			"template": {
				"spec": {
					Doc("containers"): patch_key("name"),
					"containers": [
						{
							"name": ctx.name,
							Doc("env"): patch_key("name"),
							"env": [
								each(For("envName, v", p.envMappings), {
									"name": envName,
									"valueFrom": {
										"secretKeyRef": {
											"name": v.secret,
											"key": one_of(envName).default(v.key),
										},
									},
								}),
							],
						},
					],
				},
			},
		},
	},
))
