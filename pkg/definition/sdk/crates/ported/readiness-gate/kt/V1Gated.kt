// gated, decompiled by structured.DecompileCrate.
package cratereadinessgate

import io.kubevela.definitions.*

/** v1Gated publishes gated. */
fun v1Gated(): String = defineComponent(
	name = "gated",
	description = "A trivial component that renders a single ConfigMap, installed only once its auxiliary tier is ready.",
	params = decl(obj(
		"message" to paramOf(oneOf("hello from the readiness gate", stringType)).describe("message is the value stored in the ConfigMap.").default("hello from the readiness gate"),
	)),
	workload = obj(
		"definition" to configMap(obj()),
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"widget" to p("message"),
			),
		)),
	),
)
