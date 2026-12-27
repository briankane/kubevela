// export2config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val exportCluster = def("ExportCluster")
private val place = hidden("place")
private val at_ = local("at")

/** export2config publishes export2config. */
fun export2config(): String = defineWorkflowStep(
	name = "export2config",
	imports = listOf("vela/kube"),
	helpers = obj(
		exportCluster to parameterSchema.with(obj(
			"type" to stringType,
			"default" to "",
		)),
	),
	description = "Export data to specified Kubernetes ConfigMap in your workflow.",
	params = decl(obj(
		"configName" to t.string().describe("Specify the name of the config map"),
		"environment" to t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"namespace" to t.string().describe("Specify the namespace of the config map").optional(),
		"data" to paramOf(obj()).describe("Specify the data of config map"),
		"cluster" to exportCluster.with(obj(
			"description" to "Specify the cluster of the config map",
		)),
	)),
	category = "Resource Management",
	idempotent = true,
	run = obj(
		// The environment's namespace and cluster, or those given.
		place to obj(
			If(p("environment").isUnset()) to obj(
				"namespace" to orElse(p("namespace"), ctx["namespace"]),
				"cluster" to p("cluster"),
			),
			If(p("environment").isSet()) to obj(
				Let("at") to orElse(at(ctx["project", "environments"], p("environment")), fail(fmt("the project has no environment {}", p("environment")))),
				"namespace" to at_["namespace"],
				"cluster" to firstOf(onlyIf(and(eq(p("cluster"), ""), eq(len(at_["clusters"]), 1)), at(at_["clusters"], 0)), onlyIf(eq(p("cluster"), ""), fail(fmt("environment {} is on several clusters: set cluster", p("environment")))), onlyIf(list.contains(at_["clusters"], p("cluster")), p("cluster")), fail(fmt("environment {} is not on cluster {}", p("environment"), p("cluster")))),
			),
		),
		"apply" to call(KubeApply.of(::ConfigMapRef), KubeApplyParamsOf<ConfigMap>(
			cluster = place["cluster"],
			value = As<ConfigMap>(configMap(obj(
				"metadata" to obj(
					"name" to p("configName"),
					"namespace" to place["namespace"],
				),
				"data" to p("data"),
			))),
		)),
	),
)
