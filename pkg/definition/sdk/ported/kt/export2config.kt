// export2config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val exportCluster = def("ExportCluster")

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
		"namespace" to t.string().describe("Specify the namespace of the config map").optional(),
		"data" to paramOf(obj()).describe("Specify the data of config map"),
		"cluster" to exportCluster.with(obj(
			"description" to "Specify the cluster of the config map",
		)),
	)),
	category = "Resource Management",
	run = obj(
		"apply" to call(KubeApply.of(::ConfigMapRef), KubeApplyParamsOf<ConfigMap>(
			cluster = p("cluster"),
			value = As<ConfigMap>(configMap(obj(
				"metadata" to obj(
					"namespace" to stringType.default(ctx["namespace"]),
					"name" to p("configName"),
					If(p("namespace").isSet()) to obj(
						"namespace" to p("namespace"),
					),
				),
				"data" to p("data"),
			))),
		)),
	),
)
