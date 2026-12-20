// service-binding, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** serviceBinding publishes service-binding. */
fun serviceBinding(): String = defineTrait(
	name = "service-binding",
	description = "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
	labels = obj(
		"ui-hidden" to "true",
	),
	params = decl(obj(
		"envMappings" to paramOf(mapType(obj(
			optional("key") to stringType,
			"secret" to stringType,
		))).describe("The mapping of environment variables to secret"),
	)),
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"containers" to marked(arr(
						obj(
							"name" to ctx["name"],
							"env" to marked(listForKV(p("envMappings"), { key_, envMapping -> obj(
									"name" to key_,
									"valueFrom" to obj(
										"secretKeyRef" to obj(
											"name" to envMapping["secret"],
											"key" to oneOf(key_).default(envMapping["key"]),
										),
									),
								) })).patchKey("name"),
						),
					)).patchKey("name"),
				),
			),
		),
	),
)
