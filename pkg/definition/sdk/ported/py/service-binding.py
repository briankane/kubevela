"""service-binding, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (Doc, context, decl, list_for_kv, map_type, one_of, optional, param_of, param_refs,
                                     patch_key, string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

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
								list_for_kv(p.envMappings, lambda envName, v: {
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
