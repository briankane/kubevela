// read-object, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val place = hidden("place")
private val at_ = local("at")

/** readObject publishes read-object. */
fun readObject(): String = defineWorkflowStep(
	name = "read-object",
	imports = listOf("vela/kube"),
	description = "Read Kubernetes objects from cluster for your workflow steps",
	params = decl(obj(
		"apiVersion" to t.string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
		"kind" to t.string().describe("Specify the kind of the object, defaults to Application").default("Application"),
		"name" to t.string().describe("Specify the name of the object"),
		"environment" to t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"namespace" to t.string().describe("The namespace of the resource you want to read").default("default"),
		"cluster" to t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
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
		"output" to call(KubeRead, KubeReadParams(
			cluster = place["cluster"],
			value = As<Map<String, Val<Any?>>>(obj(
				"apiVersion" to p("apiVersion"),
				"kind" to p("kind"),
				"metadata" to obj(
					"name" to p("name"),
					"namespace" to place["namespace"],
				),
			)),
		)),
	),
)
