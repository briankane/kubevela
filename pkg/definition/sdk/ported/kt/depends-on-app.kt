// depends-on-app, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val apply = local("apply")
private val configMap_ = local("configMap")
private val dependsOn = local("dependsOn")
private val template = local("template")

/** dependsOnApp publishes depends-on-app. */
fun dependsOnApp(): String = defineWorkflowStep(
	name = "depends-on-app",
	imports = listOf("vela/builtin", "vela/kube"),
	description = "Wait for the specified Application to complete.",
	category = "Application Delivery",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the dependent Application"),
		"namespace" to t.string().describe("Specify the namespace of the dependent Application"),
	)),
	run = obj(
		"dependsOn" to call(KubeRead, KubeReadParams(
			value = As<Map<String, Val<Any?>>>(application(obj(
				"metadata" to obj(
					"name" to p("name"),
					"namespace" to p("namespace"),
				),
			))),
		)),
		// An Application has no status.status until it is first reconciled, and the step waits for it.
		"load" to obj(
			If(dependsOn["\$returns"]["err"].isSet()) to obj(
				"configMap" to call(KubeRead, KubeReadParams(
					value = As<Map<String, Val<Any?>>>(configMap(obj(
						"metadata" to obj(
							"name" to p("name"),
							"namespace" to p("namespace"),
						),
					))),
				)),
				"template" to at(configMap_["\$returns"]["value"]["data"], "application"),
				"apply" to call(KubeApply, KubeApplyParams(
					value = As<Map<String, Val<Any?>>>(yaml.unmarshal(template)),
				)),
				"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
					`continue` = As<Boolean>(firstOf(each(If(apply["\$returns"]["value"]["status"]["status"].isSet()), eq(apply["\$returns"]["value"]["status"]["status"], "running")), false)),
				)),
			),
			If(not(dependsOn["\$returns"]["err"].isSet())) to obj(
				"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
					`continue` = As<Boolean>(firstOf(each(If(dependsOn["\$returns"]["value"]["status"]["status"].isSet()), eq(dependsOn["\$returns"]["value"]["status"]["status"], "running")), false)),
				)),
			),
		),
	),
)
