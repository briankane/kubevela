// vela-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val cfg = hidden("cfg")
private val consumerNamespace = hidden("consumerNamespace")

/** velaConfig publishes vela-config. */
fun velaConfig(): String = defineSource(
	name = "vela-config",
	imports = listOf("vela/velaconfig"),
	description = "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.",
	schema = obj(
		Doc("properties") to sensitive(),
		"properties" to anyType,
		"template" to obj(
			"name" to stringType,
			optional("namespace") to stringType,
		),
		"output" to obj(
			"apiVersion" to stringType,
			"kind" to stringType,
			"name" to stringType,
			optional("namespace") to stringType,
		),
		"outputs" to mapType(obj(
			"apiVersion" to stringType,
			"kind" to stringType,
			"name" to stringType,
			optional("namespace") to stringType,
		)),
	),
	storage = obj(
		"storageTTL" to "5m",
		"onStaleFailure" to "use-stale",
	),
	params = decl(obj(
		"name" to t.string().describe("Name of the Config"),
		"namespace" to t.string().describe("Namespace it lives in. Defaults to vela-system.").optional(),
	)),
	run = obj(
		// Which configs a source may read depends on the namespace of the Application it resolves
		// for, so the resolved value is cached per namespace rather than shared across them.
		consumerNamespace to ctx["appNamespace"],
		cfg to all(VelaconfigRead, obj(
			"\$params" to obj(
				"name" to p("name"),
				If(p("namespace").isSet()) to obj(
					"namespace" to p("namespace"),
				),
			),
		)),
		"output" to obj(
			"properties" to cfg["\$returns", "properties"],
			"template" to cfg["\$returns", "template"],
			"output" to cfg["\$returns", "output"],
			"outputs" to cfg["\$returns", "outputs"],
		),
	),
)
