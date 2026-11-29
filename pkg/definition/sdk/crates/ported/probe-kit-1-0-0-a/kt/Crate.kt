// The probe-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateprobekit100a

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("probe-kit", "1.0.0")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"build" to "a",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "probe-kit-build",
		),
	))
	c.line("v1")
		.definition(v1Probe())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"build" to "a",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "probe-kit-v1-line",
			),
		))
	println(c.publish())
}
