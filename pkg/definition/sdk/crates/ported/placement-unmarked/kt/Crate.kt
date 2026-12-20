// The placement-unmarked crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateplacementunmarked

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("placement-unmarked", "1.0.0")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"role" to "config",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "placement-unmarked-config",
		),
	))
	c.line("v1")
		.definition(v1Note())
	println(c.publish())
}
