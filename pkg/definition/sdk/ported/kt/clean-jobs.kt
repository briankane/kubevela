// clean-jobs, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val filter = local("filter")
private val targetNamespace = local("targetNamespace")

/** cleanJobs publishes clean-jobs. */
fun cleanJobs(): String = defineWorkflowStep(
	name = "clean-jobs",
	imports = listOf("vela/kube"),
	description = "clean applied jobs in the cluster",
	category = "Resource Management",
	params = decl(obj(
		"labelselector" to paramOf(objectType).optional(),
		"namespace" to t.string().defaultFrom(ctx["namespace"]),
	)),
	run = obj(
		// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		Let("targetNamespace") to cue("\"\\(params.namespace.value)\""),
		Let("filter") to obj(
			"namespace" to targetNamespace,
			If(p("labelselector").isSet()) to obj(
				"matchingLabels" to p("labelselector"),
			),
			If(not(p("labelselector").isSet())) to obj(
				"matchingLabels" to obj(
					"workflow.oam.dev/name" to ctx["name"],
				),
			),
		),
		"cleanJobs" to call(KubeDelete, KubeDeleteParams(
			value = As<KubeDeleteParamsValue>(job(obj(
				"metadata" to obj(
					"name" to ctx["name"],
					"namespace" to targetNamespace,
				),
			))),
			filter = filter,
		)),
		"cleanPods" to call(KubeDelete, KubeDeleteParams(
			value = KubeDeleteParamsValue(
				apiVersion = v<String>("v1"),
				kind = v<String>("pod"),
				metadata = KubeDeleteParamsValueMetadata(
					name = ctx["name"],
					namespace = targetNamespace,
				),
			),
			filter = filter,
		)),
	),
)
