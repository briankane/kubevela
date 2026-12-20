// The mod-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratemodkit100

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("mod-kit", "1.0.0")
	c.line("v1")
		.source(mapOf(
			"name" to "mod-defs",
			"version" to "1.0.0",
		))
	c.line("v2")
		.source(mapOf(
			"name" to "mod-defs",
			"version" to "2.0.0",
		))
	println(c.publish())
}
