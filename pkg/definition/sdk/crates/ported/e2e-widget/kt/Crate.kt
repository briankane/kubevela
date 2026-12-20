// The e2e-widget crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratee2ewidget

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("e2e-widget", "1.0.0")
	c.line("v1")
		.definition(v1E2eWidget())
	println(c.publish())
}
