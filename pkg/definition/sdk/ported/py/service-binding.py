"""service-binding, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"service-binding",
	{
		"description": "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
		"labels": {
			"ui-hidden": "true",
		},
		"appliesTo": [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		],
		"params": decl({
			"envMappings": cue_type(r'''{
	[string]: {
		key?:   string
		secret: string
	}
}''').describe("The mapping of environment variables to secret"),
		}),
		"patch": {
			"spec": {
				"template": {
					"spec": {
						Doc("containers"): "+patchKey=name",
						"containers": [
							{
								"name": ctx.name,
								Doc("env"): "+patchKey=name",
								"env": [
									each(For("envName, v", p.envMappings), {
										"name": cue("envName"),
										"valueFrom": {
											"secretKeyRef": {
												"name": cue("v.secret"),
												"key": cue("*v.key | envName"),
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
	},
))
