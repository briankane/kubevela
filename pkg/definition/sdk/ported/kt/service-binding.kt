// service-binding, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val envName = local("envName")
private val v_ = local("v")

/** serviceBinding publishes service-binding. */
fun serviceBinding(): String = defineTrait(
	name = "service-binding",
	description = "Binding secrets of cloud resources to component env. This definition is DEPRECATED, please use 'storage' instead.",
	labels = obj(
		"ui-hidden" to "true",
	),
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
		"jobs.batch",
	),
	params = decl(obj(
		"envMappings" to paramOf(mapType(obj(
			optional("key") to stringType,
			"secret" to stringType,
		))).describe("The mapping of environment variables to secret"),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					Doc("containers") to patchKey("name"),
					"containers" to arr(
						obj(
							"name" to ctx["name"],
							Doc("env") to patchKey("name"),
							"env" to arr(
								each(For("envName, v", p("envMappings")), obj(
									"name" to envName,
									"valueFrom" to obj(
										"secretKeyRef" to obj(
											"name" to v_["secret"],
											"key" to oneOf(envName).default(v_["key"]),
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
)
