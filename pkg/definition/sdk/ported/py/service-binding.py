"""service-binding, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (context, decl, list_for_kv, map_type, marked, one_of, optional, param_of,
                                     param_refs, string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"service-binding",
	description="Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
	labels={
		"ui-hidden": "true",
	},
	params=decl({
		"envMappings": param_of(map_type({
	optional("key"): string_type,
	"secret": string_type,
})).describe("The mapping of environment variables to secret"),
	}),
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	],
	patch={
		"spec": {
			"template": {
				"spec": {
					"containers": marked([
						{
							"name": ctx.name,
							"env": marked(list_for_kv(p.envMappings, lambda key_, envMapping: {
									"name": key_,
									"valueFrom": {
										"secretKeyRef": {
											"name": envMapping.secret,
											"key": one_of(key_).default(envMapping.key),
										},
									},
								})).patch_key("name"),
						},
					]).patch_key("name"),
				},
			},
		},
	},
))
