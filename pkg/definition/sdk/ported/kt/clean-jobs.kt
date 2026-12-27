// clean-jobs, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val place = hidden("place")
private val at_ = local("at")
private val filter = local("filter")
private val targetNamespace = local("targetNamespace")

/** cleanJobs publishes clean-jobs. */
fun cleanJobs(): String = defineWorkflowStep(
	name = "clean-jobs",
	imports = listOf("vela/kube"),
	description = "clean applied jobs in the cluster",
	params = decl(obj(
		"labelselector" to paramOf(objectType).optional(),
		"namespace" to t.string().defaultFrom(ctx["namespace"]),
		"cluster" to t.string().describe("The cluster to clean, default is the current control plane cluster").default(""),
		"environment" to t.string().describe("The project's environment to use, in place of a namespace").optional(),
	)),
	category = "Resource Management",
	idempotent = true,
	run = obj(
		// The environment's namespace and cluster, or those given.
		place to obj(
			If(p("environment").isUnset()) to obj(
				"namespace" to p("namespace"),
				"cluster" to p("cluster"),
			),
			If(p("environment").isSet()) to obj(
				Let("at") to orElse(at(ctx["project", "environments"], p("environment")), fail(fmt("the project has no environment {}", p("environment")))),
				"namespace" to at_["namespace"],
				"cluster" to firstOf(onlyIf(and(eq(p("cluster"), ""), eq(len(at_["clusters"]), 1)), at(at_["clusters"], 0)), onlyIf(eq(p("cluster"), ""), fail(fmt("environment {} is on several clusters: set cluster", p("environment")))), onlyIf(list.contains(at_["clusters"], p("cluster")), p("cluster")), fail(fmt("environment {} is not on cluster {}", p("environment"), p("cluster")))),
			),
		),
		// Interpolating resolves the parameter's default before it meets kube.#Delete's own default.
		Let("targetNamespace") to fmt("{}", place["namespace"]),
		Let("filter") to obj(
			"namespace" to targetNamespace,
			If(p("labelselector").isSet()) to obj(
				"matchingLabels" to p("labelselector"),
			),
			If(p("labelselector").isUnset()) to obj(
				"matchingLabels" to obj(
					"workflow.oam.dev/name" to ctx["name"],
				),
			),
		),
		"cleanJobs" to call(KubeDelete, KubeDeleteParams(
			cluster = place["cluster"],
			value = As<KubeDeleteParamsValue>(job(obj(
				"metadata" to obj(
					"name" to ctx["name"],
					"namespace" to targetNamespace,
				),
			))),
			filter = filter,
		)),
		"cleanPods" to call(KubeDelete, KubeDeleteParams(
			cluster = place["cluster"],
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
