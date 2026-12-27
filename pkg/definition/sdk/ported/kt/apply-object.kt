// apply-object, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val place = hidden("place")
private val at_ = local("at")

/** applyObject publishes apply-object. */
fun applyObject(): String = defineWorkflowStep(
	name = "apply-object",
	imports = listOf("vela/kube"),
	description = "Apply raw kubernetes objects for your workflow steps",
	params = decl(obj(
		"value" to paramOf(objectType).describe("Specify Kubernetes native resource object to be applied"),
		"environment" to t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"cluster" to t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	)),
	category = "Resource Management",
	idempotent = true,
	run = obj(
		// The environment's namespace and cluster, or those given.
		place to obj(
			If(p("environment").isUnset()) to obj(
				"cluster" to p("cluster"),
			),
			If(p("environment").isSet()) to obj(
				Let("at") to orElse(at(ctx["project", "environments"], p("environment")), fail(fmt("the project has no environment {}", p("environment")))),
				"namespace" to at_["namespace"],
				"cluster" to firstOf(onlyIf(and(eq(p("cluster"), ""), eq(len(at_["clusters"]), 1)), at(at_["clusters"], 0)), onlyIf(eq(p("cluster"), ""), fail(fmt("environment {} is on several clusters: set cluster", p("environment")))), onlyIf(list.contains(at_["clusters"], p("cluster")), p("cluster")), fail(fmt("environment {} is not on cluster {}", p("environment"), p("cluster")))),
			),
		),
		"apply" to KubeApply.callWith(obj(
			"value" to p("value"),
			"cluster" to place["cluster"],
			If(p("environment").isSet()) to obj(
				"value" to obj(
					"metadata" to obj(
						"namespace" to place["namespace"],
					),
				),
			),
		)),
	),
)
