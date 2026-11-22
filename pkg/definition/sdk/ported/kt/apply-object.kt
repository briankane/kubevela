// apply-object, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** applyObject publishes apply-object. */
fun applyObject(): String = defineWorkflowStep(
	name = "apply-object",
	imports = listOf("vela/kube"),
	description = "Apply raw kubernetes objects for your workflow steps",
	category = "Resource Management",
	params = decl(obj(
		"value" to paramOf(objectType).describe("Specify Kubernetes native resource object to be applied"),
		"cluster" to t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
	)),
	run = obj(
		"apply" to call(KubeApply, KubeApplyParams(
			value = p("value"),
			cluster = p("cluster"),
		)),
	),
)
