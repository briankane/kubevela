// read-object, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** readObject publishes read-object. */
fun readObject(): String = define(
	kind = "workflow-step",
	name = "read-object",
	imports = listOf("vela/kube"),
	spec = obj(
		"description" to "Read Kubernetes objects from cluster for your workflow steps",
		"category" to "Resource Management",
		"params" to decl(obj(
			"apiVersion" to t.string().describe("Specify the apiVersion of the object, defaults to 'core.oam.dev/v1beta1'").default("core.oam.dev/v1beta1"),
			"kind" to t.string().describe("Specify the kind of the object, defaults to Application").default("Application"),
			"name" to t.string().describe("Specify the name of the object"),
			"namespace" to t.string().describe("The namespace of the resource you want to read").default("default"),
			"cluster" to t.string().describe("The cluster you want to apply the resource to, default is the current control plane cluster").default(""),
		)),
		"run" to obj(
			"output" to call(KubeRead, KubeReadParams(
				cluster = p("cluster"),
				value = As<Map<String, Val<Any?>>>(obj(
					"apiVersion" to p("apiVersion"),
					"kind" to p("kind"),
					"metadata" to obj(
						"name" to p("name"),
						"namespace" to p("namespace"),
					),
				)),
			)),
		),
	),
)
