// default, decompiled by structured.DecompileCrate.
package cratekeywords

import io.kubevela.definitions.*

/** v1Default publishes default. */
fun v1Default(): String = defineComponent(
	name = "default",
	description = "A component named default.",
	params = decl(obj(
		"class" to paramOf(oneOf("c", stringType)).default("c"),
		"type" to paramOf(oneOf("t", stringType)).default("t"),
		"fn" to paramOf(oneOf("f", stringType)).default("f"),
		"match" to paramOf(oneOf("m", stringType)).default("m"),
		"object" to paramOf(oneOf("o", stringType)).default("o"),
		"in" to paramOf(oneOf("i", stringType)).default("i"),
		"is" to paramOf(oneOf("is", stringType)).default("is"),
		"self" to paramOf(oneOf("s", stringType)).default("s"),
		"val" to paramOf(oneOf("v", stringType)).default("v"),
		"let" to paramOf(oneOf("l", stringType)).default("l"),
		"None" to paramOf(oneOf("n", stringType)).default("n"),
		"true" to paramOf(oneOf(true, boolType)).default(true),
		"max-replicas" to paramOf(oneOf(3, intType)).default(3),
	)),
	workload = obj(
		"type" to "autodetects.core.oam.dev",
		"resource" to configMap(obj(
			"metadata" to obj(
				"name" to ctx["name"],
			),
			"data" to obj(
				"class" to p("class"),
				"type" to p("type"),
				"fn" to p("fn"),
				"match" to p("match"),
				"object" to p("object"),
				"in" to p("in"),
				"is" to p("is"),
				"self" to p("self"),
				"val" to p("val"),
				"let" to p("let"),
				"None" to p("None"),
				"true" to fmt("{}", p("true")),
				"max-replicas" to fmt("{}", p("max-replicas")),
			),
		)),
	),
)
