// stamp, decompiled by structured.DecompileCrate.
package cratelongnamesforthekuberneteslimits

import io.kubevela.definitions.*

/** v1alpha1Stamp publishes stamp. */
fun v1alpha1Stamp(): String = defineTrait(
	name = "stamp",
	description = "A trait with a long installed name.",
	params = decl(obj(
	)),
	appliesTo = arr(
		"*",
	),
	patch = obj(
		"metadata" to obj(
			"labels" to obj(
				"stamped" to "yes",
			),
		),
	),
)
