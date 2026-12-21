// The param-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateparamkit100

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("param-kit", "1.0.0")
	c.parameter("{\n\ttier: *\"standard\" | \"premium\"\n\ttags?: [string]: string\n}")
	c.line("v1")
		.definition(v1Meter())
	c.line("v2")
		.definition(v2Dial())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"line" to "v2",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "param-kit-v2-config",
			),
		))
	println(c.publish())
}
