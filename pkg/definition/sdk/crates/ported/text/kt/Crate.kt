// The text crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratetext

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("text", "1.0.0-rc.1+build.7")
	c.resource(mapOf(
		"apiVersion" to "v1",
		"data" to mapOf(
			"backslash" to "C:\\temp\\new",
			"cue-ish" to "x: 1, y: [2, 3]",
			"dollar-brace" to "\${HOME}",
			"empty" to "",
			"interp" to "\\(not.cue) and \${not.shell} and {{not.go}}",
			"key with spaces" to "spaced",
			"key.with.dots" to "dotted",
			"key/with/slashes" to "slashed",
			"multi" to "line one\n  indented two\nline three with trailing spaces   \n",
			"quote" to "she said \"hi\" and \\n is not a newline",
			"tab" to "a\tb",
		),
		"kind" to "ConfigMap",
		"metadata" to mapOf(
			"annotations" to mapOf(
				"note" to "üñíçødé ✓ — 日本語 🚀",
			),
			"labels" to mapOf(
				"app.kubernetes.io/name" to "text",
			),
			"name" to "text-strings",
			"namespace" to "vela-system",
		),
	))
	c.line("v1")
		.definition(v1Say())
	println(c.publish())
}
