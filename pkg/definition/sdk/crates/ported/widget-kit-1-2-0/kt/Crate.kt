// The widget-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratewidgetkit120

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("widget-kit", "1.2.0")
	c.resource(mapOf(
		"apiVersion" to "apiextensions.k8s.io/v1",
		"kind" to "CustomResourceDefinition",
		"metadata" to mapOf(
			"name" to "widgets.kit.example.com",
		),
		"spec" to mapOf(
			"group" to "kit.example.com",
			"names" to mapOf(
				"kind" to "Widget",
				"listKind" to "WidgetList",
				"plural" to "widgets",
				"singular" to "widget",
			),
			"scope" to "Namespaced",
			"versions" to listOf(
				mapOf(
					"additionalPrinterColumns" to listOf(
						mapOf(
							"jsonPath" to ".spec.classRef",
							"name" to "Class",
							"type" to "string",
						),
						mapOf(
							"jsonPath" to ".spec.apiLine",
							"name" to "Line",
							"type" to "string",
						),
					),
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
		"apiVersion" to "apiextensions.k8s.io/v1",
		"kind" to "CustomResourceDefinition",
		"metadata" to mapOf(
			"name" to "widgetclasses.kit.example.com",
		),
		"spec" to mapOf(
			"group" to "kit.example.com",
			"names" to mapOf(
				"kind" to "WidgetClass",
				"listKind" to "WidgetClassList",
				"plural" to "widgetclasses",
				"singular" to "widgetclass",
			),
			"scope" to "Cluster",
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
		"apiVersion" to "v1",
		"data" to mapOf(
			"crate" to "widget-kit",
			"crateVersion" to "1.2.0",
			"disabledLines" to "v1beta1,v2",
			"renderedFrom" to "auxiliary/10-crate-info.cue",
			"servedLines" to "v1",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"labels" to mapOf(
				"kit.example.com/tier" to "crate",
			),
			"name" to "widget-kit-crate-info",
		),
	))
	c.resource(mapOf(
		"apiVersion" to "rbac.authorization.k8s.io/v1",
		"kind" to "ClusterRole",
		"metadata" to mapOf(
			"labels" to mapOf(
				"kit.example.com/tier" to "crate",
			),
			"name" to "widget-kit-viewer",
		),
		"rules" to listOf(
			mapOf(
				"apiGroups" to listOf(
					"kit.example.com",
				),
				"resources" to listOf(
					"widgets",
					"widgetclasses",
				),
				"verbs" to listOf(
					"get",
					"list",
					"watch",
				),
			),
		),
	))
	c.line("v1")
		.definition(v1Gauge())
		.definition(v1Labeler())
		.definition(v1Note())
		.definition(v1Widget())
		.resource(mapOf(
			"apiVersion" to "kit.example.com/v1alpha1",
			"kind" to "WidgetClass",
			"metadata" to mapOf(
				"labels" to mapOf(
					"kit.example.com/line" to "v1",
					"kit.example.com/tier" to "line",
				),
				"name" to "widget-kit-v1-standard",
			),
			"spec" to mapOf(
				"colors" to listOf(
					"blue",
					"red",
					"green",
				),
				"line" to "v1",
				"maxReplicas" to 3,
			),
		))
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"configRevision" to "2",
				"defaultClass" to "widget-kit-v1-standard",
				"line" to "v1",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"labels" to mapOf(
					"kit.example.com/line" to "v1",
					"kit.example.com/tier" to "line",
				),
				"name" to "widget-kit-v1-line-config",
			),
		))
	c.line("v1beta1")
		.enabled(false)
		.definition(v1beta1Widget())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"line" to "v1beta1",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "widget-kit-v1beta1-preview",
			),
		))
	c.line("v2")
		.enabled(false)
		.definition(v2Labeler())
		.definition(v2Widget())
		.resource(mapOf(
			"apiVersion" to "kit.example.com/v1alpha1",
			"kind" to "WidgetClass",
			"metadata" to mapOf(
				"labels" to mapOf(
					"kit.example.com/line" to "v2",
					"kit.example.com/tier" to "line",
				),
				"name" to "widget-kit-v2-premium",
			),
			"spec" to mapOf(
				"line" to "v2",
				"sizes" to listOf(
					"S",
					"M",
					"L",
				),
			),
		))
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"defaultClass" to "widget-kit-v2-premium",
				"line" to "v2",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"labels" to mapOf(
					"kit.example.com/line" to "v2",
					"kit.example.com/tier" to "line",
				),
				"name" to "widget-kit-v2-line-config",
			),
		))
	println(c.publish())
}
