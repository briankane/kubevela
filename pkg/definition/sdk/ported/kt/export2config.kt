// export2config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** export2config publishes export2config. */
fun export2config(): String = define(
	kind = "workflow-step",
	name = "export2config",
	imports = listOf("vela/kube"),
	helpers = obj(
		"#ExportCluster" to all(cue("definition.#Parameter"), obj(
			"type" to cue("string"),
			"default" to "",
		)),
	),
	spec = obj(
		"description" to "Export data to specified Kubernetes ConfigMap in your workflow.",
		"category" to "Resource Management",
		"params" to decl(obj(
			"configName" to t.string().describe("Specify the name of the config map"),
			"namespace" to t.string().describe("Specify the namespace of the config map").optional(),
			"data" to t.cue("{}").describe("Specify the data of config map"),
			"cluster" to rawParam("#ExportCluster & {description: \"Specify the cluster of the config map\"}"),
		)),
		"run" to obj(
			"apply" to call(KubeApply, KubeApplyParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "v1",
					"kind" to "ConfigMap",
					"metadata" to obj(
						"namespace" to cue("*context.namespace | string"),
						"name" to p("configName"),
						If(p("namespace").isSet()) to obj(
							"namespace" to p("namespace"),
						),
					),
					"data" to p("data"),
				)),
				cluster = p("cluster"),
			)),
		),
	),
)
