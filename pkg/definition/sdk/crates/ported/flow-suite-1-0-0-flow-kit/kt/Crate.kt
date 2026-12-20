// The flow-kit crate, decompiled by structured.DecompileCrate. It prints the crate document.
package crateflowsuite100flowkit

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("flow-kit", "1.0.0")
	c.line("v1")
		.definition(v1FlowConfig())
		.definition(v1FlowNote())
		.definition(v1FlowTag())
	println(c.publish())
}
