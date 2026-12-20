// The null-defaults crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratenulldefaults

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("null-defaults", "1.0.0")
	c.line("v1")
		.definition(v1Nullable())
	println(c.publish())
}
