// The store crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratestore

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("store", "1.0.0")
	c.placement("runtime")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"role" to "defaults",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "store-defaults",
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
			"name" to "store-admission",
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
			"name" to "store-keep-runtime",
		),
	))
	c.line("v1")
		.placement("runtime")
		.definition(v1Bucket())
		.definition(v1Note())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"role" to "line",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "store-v1-line",
			),
		))
	println(c.publish())
}
