// The placed-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateplacementinline100placedkit

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("placed-kit", "0.1.0")
	c.placement("runtime")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"placement" to "runtime",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "placed-kit-defaults",
			"namespace" to "default",
		),
	))
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"placement" to "hub",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"annotations" to mapOf(
				"resource.oam.dev/placement" to "hub",
			),
			"name" to "placed-kit-admission",
			"namespace" to "default",
		),
	))
	c.line("v1")
		.definition(v1Note())
	println(c.publish())
}
