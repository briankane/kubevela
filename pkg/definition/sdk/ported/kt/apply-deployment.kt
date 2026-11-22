// apply-deployment, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** applyDeployment publishes apply-deployment. */
fun applyDeployment(): String = define(
	kind = "workflow-step",
	name = "apply-deployment",
	imports = listOf("vela/builtin", "vela/kube"),
	spec = obj(
		"description" to "Apply deployment with specified image and cmd.",
		"alias" to "",
		"category" to "Resource Management",
		"params" to decl(obj(
			"image" to t.string(),
			"replicas" to t.int().default(1),
			"cluster" to t.string().default(""),
			"cmd" to t.list(t.string()).optional(),
		)),
		"run" to obj(
			"output" to call(KubeApply, KubeApplyParams(
				cluster = p("cluster"),
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "apps/v1",
					"kind" to "Deployment",
					"metadata" to obj(
						"name" to ctx["stepName"],
						"namespace" to ctx["namespace"],
					),
					"spec" to obj(
						"selector" to obj(
							"matchLabels" to obj(
								"workflow.oam.dev/step-name" to cue("\"\\(context.name)-\\(context.stepName)\""),
							),
						),
						"replicas" to p("replicas"),
						"template" to obj(
							"metadata" to obj(
								"labels" to obj(
									"workflow.oam.dev/step-name" to cue("\"\\(context.name)-\\(context.stepName)\""),
								),
							),
							"spec" to obj(
								"containers" to arr(
									obj(
										"name" to ctx["stepName"],
										"image" to p("image"),
										If(p("cmd").isSet()) to obj(
											"command" to p("cmd"),
										),
									),
								),
							),
						),
					),
				)),
			)),
			// Kubernetes omits readyReplicas while it is zero.
			Let("readyReplicas") to cue("[if output.\$returns.value.status.readyReplicas != _|_ {output.\$returns.value.status.readyReplicas}, 0][0]"),
			"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
				`continue` = As<Boolean>(eq(cue("readyReplicas"), p("replicas"))),
			)),
		),
	),
)
