// The dollar-data crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratedollardata

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("dollar-data", "1.0.0")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"json" to "{\"\$cue\": \"x\"}",
			"lower" to "\$home",
			"only" to "\$",
			"ref" to "\$(context.name)",
			"shell" to "\$HOME",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"name" to "dollar-data-vars",
			"namespace" to "vela-system",
		),
	))
	c.line("v1")
		.definition(v1Note())
		.resource(mapOf(
			"apiVersion" to "v1",
			"data" to mapOf(
				"args" to "\$(ARGS) \$1",
			),
			"kind" to "ConfigMap",
			"metadata" to mapOf(
				"name" to "dollar-data-args",
				"namespace" to "vela-system",
			),
		))
	println(c.publish())
}
