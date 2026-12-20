// The widget-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratebrokenimportsinline103widgetkit

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("widget-kit", "1.0.0")
	c.line("v1")
		.definition(v1Widget())
	println(c.publish())
}
