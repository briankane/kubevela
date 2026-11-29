// gadget, decompiled by structured.DecompileCrate.
package cratekitsuiteinline100gadgetkitinline

import io.kubevela.definitions.*

/** v1Gadget publishes gadget. */
fun v1Gadget(): String = defineComponent(
	name = "gadget",
	description = "gadget-kit-inline v1 Gadget custom resource.",
	params = decl(obj(
		"mode" to t.enum("eco", "turbo").describe("Gadget mode").default("eco"),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to obj(
			"apiVersion" to "kitinline.example.com/v1alpha1",
			"kind" to "Gadget",
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"spec" to obj(
				"apiLine" to "v1",
				"mode" to p("mode"),
			),
		),
	),
)
