// depends-on-app, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** dependsOnApp publishes depends-on-app. */
fun dependsOnApp(): String = define(
	kind = "workflow-step",
	name = "depends-on-app",
	imports = listOf("encoding/yaml", "vela/builtin", "vela/kube"),
	spec = obj(
		"description" to "Wait for the specified Application to complete.",
		"category" to "Application Delivery",
		"params" to decl(obj(
			"name" to t.string().describe("Specify the name of the dependent Application"),
			"namespace" to t.string().describe("Specify the namespace of the dependent Application"),
		)),
		"run" to obj(
			"dependsOn" to call(KubeRead, KubeReadParams(
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to "core.oam.dev/v1beta1",
					"kind" to "Application",
					"metadata" to obj(
						"name" to p("name"),
						"namespace" to p("namespace"),
					),
				)),
			)),
			// An Application has no status.status until it is first reconciled, and the step waits for it.
			"load" to obj(
				If(cue("dependsOn.\$returns.err").isSet()) to obj(
					"configMap" to call(KubeRead, KubeReadParams(
						value = As<Map<String, Val<Any?>>>(obj(
							"apiVersion" to "v1",
							"kind" to "ConfigMap",
							"metadata" to obj(
								"name" to p("name"),
								"namespace" to p("namespace"),
							),
						)),
					)),
					"template" to cue("configMap.\$returns.value.data[\"application\"]"),
					"apply" to call(KubeApply, KubeApplyParams(
						value = cue("yaml.Unmarshal(template)"),
					)),
					"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
						`continue` = cue("[if apply.\$returns.value.status.status != _|_ {apply.\$returns.value.status.status == \"running\"}, false][0]"),
					)),
				),
				If(not(cue("dependsOn.\$returns.err").isSet())) to obj(
					"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
						`continue` = cue("[if dependsOn.\$returns.value.status.status != _|_ {dependsOn.\$returns.value.status.status == \"running\"}, false][0]"),
					)),
				),
			),
		),
	),
)
