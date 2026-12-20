// lifecycle, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val lifeCycleHandler = def("LifeCycleHandler")
private val port = def("Port")
private val podTrait = local("PodTrait")

/** lifecycle publishes lifecycle. */
fun lifecycle(): String = defineTrait(
	name = "lifecycle",
	helpers = obj(
		// A trait patching the pod template of the common pod-owning workloads, which
		// restarts their pods.
		Let("PodTrait") to traitSchema.with(obj(
			"podDisruptive" to true,
			"appliesTo" to listType(stringType).default(arr(
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			)),
		)),
		port to intType.min(1).max(65535),
		lifeCycleHandler to obj(
			optional("exec") to obj(
				"command" to listType(stringType),
			),
			optional("httpGet") to obj(
				optional("path") to stringType,
				"port" to port,
				optional("host") to stringType,
				"scheme" to oneOf("HTTPS").default("HTTP"),
				optional("httpHeaders") to listType(obj(
					"name" to stringType,
					"value" to stringType,
				)),
			),
			optional("tcpSocket") to obj(
				"port" to port,
				optional("host") to stringType,
			),
		),
	),
	with = listOf(podTrait),
	description = "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params = decl(obj(
		"postStart" to paramOf(lifeCycleHandler).optional(),
		"preStop" to paramOf(lifeCycleHandler).optional(),
	)),
	patch = obj(
		"spec" to obj(
			"template" to obj(
				"spec" to obj(
					"containers" to listType(obj(
						"lifecycle" to obj(
							If(p("postStart").isSet()) to obj(
								"postStart" to p("postStart"),
							),
							If(p("preStop").isSet()) to obj(
								"preStop" to p("preStop"),
							),
						),
					)),
				),
			),
		),
	),
)
