// service-binding, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** serviceBinding publishes service-binding. */
fun serviceBinding(): String = define(
	kind = "trait",
	name = "service-binding",
	spec = obj(
		"description" to "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
		"labels" to obj(
			"ui-hidden" to "true",
		),
		"appliesTo" to arr(
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
		),
		"params" to decl(obj(
			"envMappings" to t.cue("""{
	[string]: {
		key?:   string
		secret: string
	}
}""").describe("The mapping of environment variables to secret"),
		)),
		"patch" to obj(
			"spec" to obj(
				"template" to obj(
					"spec" to obj(
						Doc("containers") to "+patchKey=name",
						"containers" to arr(
							obj(
								"name" to ctx["name"],
								Doc("env") to "+patchKey=name",
								"env" to arr(
									each(For("envName, v", p("envMappings")), obj(
										"name" to cue("envName"),
										"valueFrom" to obj(
											"secretKeyRef" to obj(
												"name" to cue("v.secret"),
												"key" to cue("*v.key | envName"),
											),
										),
									)),
								),
							),
						),
					),
				),
			),
		),
	),
)
