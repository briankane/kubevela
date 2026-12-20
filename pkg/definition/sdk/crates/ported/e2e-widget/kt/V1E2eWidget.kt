// e2e-widget, decompiled by structured.DecompileCrate.
package cratee2ewidget

import io.kubevela.definitions.*

/** v1E2eWidget publishes e2e-widget. */
fun v1E2eWidget(): String = defineComponent(
	name = "e2e-widget",
	description = "A trivial component that renders a single ConfigMap, used as an e2e crate fixture.",
	params = decl(obj(
		"message" to paramOf(oneOf("hello from e2e-widget", stringType)).describe("message is the value stored in the ConfigMap.").default("hello from e2e-widget"),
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
