// The param-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateparamkit200

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("param-kit", "2.0.0")
	c.line("v1")
		.definition(v1Meter())
	println(c.publish())
}
