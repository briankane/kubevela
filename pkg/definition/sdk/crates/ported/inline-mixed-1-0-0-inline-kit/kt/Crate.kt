// The inline-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateinlinemixed100inlinekit

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("inline-kit", "0.1.0")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"crateVersion" to "0.1.0",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "inline-kit-crate-info",
		),
	))
	c.line("v1")
		.definition(v1Bucket())
	println(c.publish())
}
