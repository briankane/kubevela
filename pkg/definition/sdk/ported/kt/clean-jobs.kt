// clean-jobs, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** cleanJobs publishes clean-jobs. */
fun cleanJobs(): String = define(
	kind = "workflow-step",
	name = "clean-jobs",
	imports = listOf("vela/kube"),
	spec = obj(
		"description" to "clean applied jobs in the cluster",
		"category" to "Resource Management",
		"params" to decl(obj(
			"labelselector" to t.cue("{...}").optional(),
			"namespace" to t.string().defaultCue("context.namespace"),
		)),
		"run" to obj(
			// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
			Let("targetNamespace") to cue("\"\\(params.namespace.value)\""),
			Let("filter") to obj(
				"namespace" to cue("targetNamespace"),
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
				value = KubeDeleteParamsValue(
					apiVersion = v<String>("batch/v1"),
					kind = v<String>("Job"),
					metadata = KubeDeleteParamsValueMetadata(
						name = ctx["name"],
						namespace = cue("targetNamespace"),
					),
				),
				filter = cue("filter"),
			)),
			"cleanPods" to call(KubeDelete, KubeDeleteParams(
				value = KubeDeleteParamsValue(
					apiVersion = v<String>("v1"),
					kind = v<String>("pod"),
					metadata = KubeDeleteParamsValueMetadata(
						name = ctx["name"],
						namespace = cue("targetNamespace"),
					),
				),
				filter = cue("filter"),
			)),
		),
	),
)
