// vela-config, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** velaConfig publishes vela-config. */
fun velaConfig(): String = defineSource(
	name = "vela-config",
	imports = listOf("vela/velaconfig"),
	description = "Reads a KubeVela Config: its properties, the ConfigTemplate it satisfies, and references to the Secret and named objects that template produced. Output values are never returned, only their references. A Config marked sensitive is refused.",
	schema = obj(
		Doc("properties") to "+sensitive",
		"properties" to cue("_"),
		"template" to obj(
			"name" to cue("string"),
			"namespace?" to cue("string"),
		),
		"output" to obj(
			"apiVersion" to cue("string"),
			"kind" to cue("string"),
			"name" to cue("string"),
			"namespace?" to cue("string"),
		),
		"outputs" to cue("""{
	[string]: {
		apiVersion: string
		kind:       string
		name:       string
		namespace?: string
	}
}"""),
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
		"_consumerNamespace" to ctx["appNamespace"],
		"_cfg" to all(cue("velaconfig.#Read"), obj(
			"\$params" to obj(
				"name" to p("name"),
				If(p("namespace").isSet()) to obj(
					"namespace" to p("namespace"),
				),
			),
		)),
		"output" to obj(
			"properties" to cue("_cfg.\$returns.properties"),
			"template" to cue("_cfg.\$returns.template"),
			"output" to cue("_cfg.\$returns.output"),
			"outputs" to cue("_cfg.\$returns.outputs"),
		),
	),
)
