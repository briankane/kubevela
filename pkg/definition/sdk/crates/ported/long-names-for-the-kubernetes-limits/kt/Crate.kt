// The long-names-for-the-kubernetes-limits crate, decompiled by structured.DecompileCrate. It prints the crate document.
package cratelongnamesforthekuberneteslimits

import io.kubevela.definitions.Crate

fun main() {
	val c = Crate("long-names-for-the-kubernetes-limits", "1.0.0")
	c.line("v1alpha1")
		.definition(v1alpha1ARatherLongDefinitionName())
		.definition(v1alpha1Stamp())
	println(c.publish())
}
