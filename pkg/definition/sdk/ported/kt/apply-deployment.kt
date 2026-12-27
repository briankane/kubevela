// apply-deployment, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val place = hidden("place")
private val at_ = local("at")
private val output = KubeApply.of(::DeploymentRef).result("output")
private val readyReplicas = local("readyReplicas")

/** applyDeployment publishes apply-deployment. */
fun applyDeployment(): String = defineWorkflowStep(
	name = "apply-deployment",
	imports = listOf("vela/builtin", "vela/kube"),
	description = "Apply deployment with specified image and cmd.",
	alias = "",
	params = decl(obj(
		"image" to t.string(),
		"replicas" to t.int().default(1),
		"cluster" to t.string().default(""),
		"environment" to t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"cmd" to t.list(t.string()).optional(),
	)),
	category = "Resource Management",
	idempotent = true,
	run = obj(
		// The environment's namespace and cluster, or those given.
		place to obj(
			If(p("environment").isUnset()) to obj(
				"namespace" to ctx["namespace"],
				"cluster" to p("cluster"),
			),
			If(p("environment").isSet()) to obj(
				Let("at") to orElse(at(ctx["project", "environments"], p("environment")), fail(fmt("the project has no environment {}", p("environment")))),
				"namespace" to at_["namespace"],
				"cluster" to firstOf(onlyIf(and(eq(p("cluster"), ""), eq(len(at_["clusters"]), 1)), at(at_["clusters"], 0)), onlyIf(eq(p("cluster"), ""), fail(fmt("environment {} is on several clusters: set cluster", p("environment")))), onlyIf(list.contains(at_["clusters"], p("cluster")), p("cluster")), fail(fmt("environment {} is not on cluster {}", p("environment"), p("cluster")))),
			),
		),
		"output" to call(KubeApply.of(::DeploymentRef), KubeApplyParamsOf<Deployment>(
			cluster = place["cluster"],
			value = As<Deployment>(deployment(obj(
				"metadata" to obj(
					"name" to ctx["stepName"],
					"namespace" to place["namespace"],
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
