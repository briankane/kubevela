// The numbers crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratenumbers

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("numbers", "1.0.0")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"kind" to "ResourceQuota",
		"metadata" to mapOf(
			"name" to "numbers-limits",
			"namespace" to "vela-system",
		),
		"spec" to mapOf(
			"hard" to mapOf(
				"pods" to "10",
			),
		),
	))
	c.resource(mapOf(
		"apiVersion" to "kit.example.com/v1",
		"kind" to "Numbers",
		"metadata" to mapOf(
			"name" to "numbers-values",
		),
		"spec" to mapOf(
			"big" to 9007199254740993L,
			"float" to 3.14159,
			"half" to 0.5,
			"list" to listOf(
				1,
				-1,
				1.5,
				9007199254740993L,
			),
			"max" to 9223372036854775807L,
			"negative" to -42,
			"tiny" to 1e-7,
			"wholeFloat" to 2,
			"zero" to 0,
		),
	))
	c.line("v1")
		.definition(v1Sized())
	println(c.publish())
}
