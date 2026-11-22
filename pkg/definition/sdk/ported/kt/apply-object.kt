// apply-object, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** applyObject publishes apply-object. */
fun applyObject(): String = define(
	kind = "workflow-step",
	name = "apply-object",
	imports = listOf("vela/kube"),
	spec = obj(
		"description" to "Apply raw kubernetes objects for your workflow steps",
		"category" to "Resource Management",
		"params" to decl(obj(
			"value" to t.cue("{...}").describe("Specify Kubernetes native resource object to be applied"),
			"cluster" to t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		)),
		"run" to obj(
			"apply" to call(KubeApply, KubeApplyParams(
				value = p("value"),
				cluster = p("cluster"),
			)),
		),
	),
)
