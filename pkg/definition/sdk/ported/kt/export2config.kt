// export2config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val exportCluster = def("ExportCluster")

/** export2config publishes export2config. */
fun export2config(): String = defineWorkflowStep(
	name = "export2config",
	imports = listOf("vela/kube"),
	helpers = obj(
		exportCluster to all(parameterSchema, obj(
			"type" to stringType,
			"default" to "",
		)),
	),
	description = "Export data to specified Kubernetes ConfigMap in your workflow.",
	category = "Resource Management",
	params = decl(obj(
		"configName" to t.string().describe("Specify the name of the config map"),
		"namespace" to t.string().describe("Specify the namespace of the config map").optional(),
		"data" to paramOf(obj()).describe("Specify the data of config map"),
		"cluster" to all(exportCluster, obj(
			"description" to "Specify the cluster of the config map",
		)),
	)),
	run = obj(
		"apply" to call(KubeApply, KubeApplyParams(
			value = As<Map<String, Val<Any?>>>(configMap(obj(
				"metadata" to obj(
					"namespace" to stringType.default(ctx["namespace"]),
					"name" to p("configName"),
					If(p("namespace").isSet()) to obj(
						"namespace" to p("namespace"),
					),
				),
				"data" to p("data"),
			))),
			cluster = p("cluster"),
		)),
	),
)
