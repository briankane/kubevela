// apply-deployment, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val output = KubeApply.of(::DeploymentRef).result("output")
private val readyReplicas = local("readyReplicas")

/** applyDeployment publishes apply-deployment. */
fun applyDeployment(): String = defineWorkflowStep(
	name = "apply-deployment",
	imports = listOf("vela/builtin", "vela/kube"),
	description = "Apply deployment with specified image and cmd.",
	alias = "",
	category = "Resource Management",
	params = decl(obj(
		"image" to t.string(),
		"replicas" to t.int().default(1),
		"cluster" to t.string().default(""),
		"cmd" to t.list(t.string()).optional(),
	)),
	run = obj(
		"output" to call(KubeApply.of(::DeploymentRef), KubeApplyParamsOf<Deployment>(
			cluster = p("cluster"),
			value = As<Deployment>(deployment(obj(
				"metadata" to obj(
					"name" to ctx["stepName"],
					"namespace" to ctx["namespace"],
				),
				"spec" to obj(
					"selector" to obj(
						"matchLabels" to obj(
							"workflow.oam.dev/step-name" to fmt("{}-{}", ctx["name"], ctx["stepName"]),
						),
					),
					"replicas" to p("replicas"),
					"template" to obj(
						"metadata" to obj(
							"labels" to obj(
								"workflow.oam.dev/step-name" to fmt("{}-{}", ctx["name"], ctx["stepName"]),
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
			))),
		)),
		// Kubernetes omits readyReplicas while it is zero.
		Let("readyReplicas") to orElse(output.returns().value.status.readyReplicas, 0),
		"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
			`continue` = As<Boolean>(eq(readyReplicas, p("replicas"))),
		)),
	),
)
