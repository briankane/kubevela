// The gadget-kit-inline crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratekitsuiteinline100gadgetkitinline

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("gadget-kit-inline", "1.0.0")
	c.resource(mapOf(
		"apiVersion" to "apiextensions.k8s.io/v1",
		"kind" to "CustomResourceDefinition",
		"metadata" to mapOf(
			"name" to "gadgets.kitinline.example.com",
		),
		"spec" to mapOf(
			"group" to "kitinline.example.com",
			"names" to mapOf(
				"kind" to "Gadget",
				"listKind" to "GadgetList",
				"plural" to "gadgets",
				"singular" to "gadget",
			),
			"scope" to "Namespaced",
			"versions" to listOf(
				mapOf(
					"name" to "v1alpha1",
					"schema" to mapOf(
						"openAPIV3Schema" to mapOf(
							"properties" to mapOf(
								"spec" to mapOf(
									"type" to "object",
									"x-kubernetes-preserve-unknown-fields" to true,
								),
							),
							"type" to "object",
						),
					),
					"served" to true,
					"storage" to true,
				),
			),
		),
	))
	c.resource(mapOf(
		"apiVersion" to "rbac.authorization.k8s.io/v1",
		"kind" to "ClusterRole",
		"metadata" to mapOf(
			"labels" to mapOf(
				"kitinline.example.com/tier" to "crate",
			),
			"name" to "gadget-kit-inline-editor",
		),
		"rules" to listOf(
			mapOf(
				"apiGroups" to listOf(
					"kitinline.example.com",
				),
				"resources" to listOf(
					"gadgets",
				),
				"verbs" to listOf(
					"get",
					"list",
					"watch",
					"create",
					"update",
					"patch",
					"delete",
				),
			),
		),
	))
	c.line("v1")
		.definition(v1Gadget())
		.definition(v1Labeler())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"defaultMode" to "eco",
				"line" to "v1",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"labels" to mapOf(
					"kitinline.example.com/line" to "v1",
					"kitinline.example.com/tier" to "line",
				),
				"name" to "gadget-kit-inline-v1-defaults",
			),
		))
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"profiles" to "eco,turbo",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"labels" to mapOf(
					"kitinline.example.com/line" to "v1",
					"kitinline.example.com/tier" to "line",
				),
				"name" to "gadget-kit-inline-v1-profile",
			),
		))
	println(c.publish())
}
