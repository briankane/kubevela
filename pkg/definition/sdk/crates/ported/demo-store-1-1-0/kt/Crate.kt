// The demo-store crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratedemostore110

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("demo-store", "1.1.0")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"owner" to "demo-store",
			"tier" to "crate",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "demo-store-shared",
		),
	))
	c.resource(mapOf(
		"apiVersion" to "v1",
		"kind" to "ServiceAccount",
		"metadata" to mapOf(
			"name" to "demo-store-runner",
		),
	))
	c.resource(mapOf(
		"apiVersion" to "v1",
		"kind" to "Secret",
		"metadata" to mapOf(
			"name" to "demo-store-shared-token",
		),
		"stringData" to mapOf(
			"token" to "REPLACE_ME",
		),
		"type" to "Opaque",
	))
	c.line("v1")
		.definition(v1Archive())
		.definition(v1Bucket())
		.definition(v1Labeler())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"line" to "v1",
				"tier" to "line",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "demo-store-v1-settings",
			),
		))
		.resource(mapOf(
			"apiVersion" to "rbac.authorization.k8s.io/v1",
			"kind" to "Role",
			"metadata" to mapOf(
				"name" to "demo-store-v1-reader",
			),
			"rules" to listOf(
				mapOf(
					"apiGroups" to listOf(
						"",
					),
					"resources" to listOf(
						"configmaps",
					),
					"verbs" to listOf(
						"get",
						"list",
						"watch",
					),
				),
			),
		))
		.resource(mapOf(
			"apiVersion" to "rbac.authorization.k8s.io/v1",
			"kind" to "RoleBinding",
			"metadata" to mapOf(
				"name" to "demo-store-v1-reader",
			),
			"roleRef" to mapOf(
				"apiGroup" to "rbac.authorization.k8s.io",
				"kind" to "Role",
				"name" to "demo-store-v1-reader",
			),
			"subjects" to listOf(
				mapOf(
					"kind" to "ServiceAccount",
					"name" to "demo-store-runner",
				),
			),
		))
	c.line("v1alpha1")
		.definition(v1alpha1Preview())
	c.line("v2")
		.definition(v2Bucket())
		.definition(v2Retention())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"crateVersion" to "1.1.0",
				"line" to "v2",
				"tier" to "line",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "demo-store-v2-settings",
			),
		))
	println(c.publish())
}
