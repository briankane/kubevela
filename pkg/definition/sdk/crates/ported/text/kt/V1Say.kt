// say, decompiled by structured.DecompileCrate.
package cratetext

import io.kubevela.definitions.*

/** v1Say publishes say. */
fun v1Say(): String = defineComponent(
	name = "say",
	description = "Says \"hello\" in üñíçødé, with a\nsecond line and a \\backslash.",
	labels = obj(
		"custom.definition.oam.dev/emoji" to "rocket",
	),
	params = decl(obj(
		"greeting" to paramOf(oneOf("héllo \"world\"\n\tand a tab", stringType)).describe("A greeting, in \"quotes\" and üñíçødé, or none at all. Then call(it) or not(it).").default("héllo \"world\"\n\tand a tab"),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"greeting" to p("greeting"),
				"with-dash" to fmt("{}-x", p("greeting")),
				"raw" to "no \\(interpolation) here",
			),
		)),
	),
)
