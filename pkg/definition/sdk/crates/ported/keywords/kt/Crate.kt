// The keywords crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratekeywords

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("keywords", "1.0.0")
	c.line("v1")
		.definition(v1Class())
		.definition(v1Default())
		.definition(v1Fn())
		.definition(v1Match())
		.definition(v1Object())
		.definition(v1Type())
		.definition(v1When())
	println(c.publish())
}
