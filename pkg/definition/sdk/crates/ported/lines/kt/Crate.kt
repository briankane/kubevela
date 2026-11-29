// The lines crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratelines

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("lines", "2.0.0")
	c.placement("hub")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"note" to "takes the crate's placement",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "lines-marker",
		),
	))
	c.line("v1")
		.definition(v1Thing())
	c.line("v10")
		.definition(v10Thing())
	c.line("v1alpha10")
		.enabled(false)
		.definition(v1alpha10Thing())
	c.line("v2beta3")
		.enabled(false)
		.definition(v2beta3Thing())
	c.line("v3")
		.placement("runtime")
		.definition(v3Thing())
	println(c.publish())
}
