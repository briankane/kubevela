// depends-on-app, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*
import io.kubevela.definitions.k8s.*

private val apply = KubeApply.result("apply")
private val configMap_ = KubeRead.of(::ConfigMapRef).result("configMap")
private val dependsOn = KubeRead.result("dependsOn")
private val template = local("template")

/** dependsOnApp publishes depends-on-app. */
fun dependsOnApp(): String = defineWorkflowStep(
	name = "depends-on-app",
	imports = listOf("vela/builtin", "vela/kube"),
	description = "Wait for the specified Application to complete.",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the dependent Application"),
		"namespace" to t.string().describe("Specify the namespace of the dependent Application"),
	)),
	category = "Application Delivery",
	idempotent = true,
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
			If(dependsOn.returns().err.isSet()) to obj(
				"configMap" to call(KubeRead.of(::ConfigMapRef), KubeReadParamsOf<ConfigMap>(
					value = As<ConfigMap>(configMap(obj(
						"metadata" to obj(
							"name" to p("name"),
							"namespace" to p("namespace"),
						),
					))),
				)),
				"template" to at(configMap_.returns().value.data, "application"),
				"apply" to call(KubeApply, KubeApplyParams(
					value = As<Map<String, Val<Any?>>>(yaml.unmarshal(template)),
				)),
				"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
					`continue` = As<Boolean>(firstOf(onlyIf(apply.returns().value["status", "status"].isSet(), eq(apply.returns().value["status", "status"], "running")), false)),
				)),
			),
			If(dependsOn.returns().err.isUnset()) to obj(
				"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
					`continue` = As<Boolean>(firstOf(onlyIf(dependsOn.returns().value["status", "status"].isSet(), eq(dependsOn.returns().value["status", "status"], "running")), false)),
				)),
			),
		),
	),
)
