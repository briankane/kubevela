// The placement-store crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateplacementstore

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("placement-store", "1.0.0")
	c.placement("runtime")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"role" to "defaults",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "placement-store-defaults",
		),
	))
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"role" to "admission",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"annotations" to mapOf(
				"resource.oam.dev/placement" to "hub",
			),
			"name" to "placement-store-admission",
		),
	))
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"role" to "keep-runtime",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"annotations" to mapOf(
				"resource.oam.dev/placement" to "runtime",
			),
			"name" to "placement-store-keep-runtime",
		),
	))
	c.line("v1")
		.placement("runtime")
		.definition(v1Note())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"role" to "v1-line",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "placement-store-v1-line",
			),
		))
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"role" to "v1-controller",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"annotations" to mapOf(
					"resource.oam.dev/placement" to "hub",
				),
				"name" to "placement-store-v1-controller",
			),
		))
	c.line("v2")
		.placement("hub")
		.definition(v2Note())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"role" to "v2-migration",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "placement-store-v2-migration",
			),
		))
	println(c.publish())
}
