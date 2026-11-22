// vela-addon, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

/** velaAddon publishes vela-addon. */
fun velaAddon(): String = define(
	kind = "source",
	name = "vela-addon",
	imports = listOf("vela/kube"),
	helpers = obj(
		"#ApplicationKind" to obj(
			"apiVersion" to "core.oam.dev/v1beta1",
			"kind" to "Application",
		),
		// A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus") to all(cue("definition.#Source"), obj(
			"storage" to obj(
				"storageTTL" to "1m",
				"onStaleFailure" to "fail",
			),
		)),
	),
	spec = all(cue("LiveStatus"), obj(
		"description" to "Whether a KubeVela addon is installed and running, and the name and namespace of the Application it built - chain into vela-app for the detail.",
		"schema" to obj(
			"installed" to cue("bool"),
			"running" to cue("bool"),
			"app" to cue("string"),
			"namespace" to cue("string"),
		),
		"params" to decl(obj(
			"name" to t.string().describe("Name of the addon, as `vela addon list` reports it"),
			"namespace" to t.string().describe("Namespace addon Applications are installed into. Set it where the chart was installed with a non-default systemDefinitionNamespace.").default("vela-system"),
		)),
		"run" to obj(
			// interpolated, so the parameter's default is settled before it meets kube.#List's own default for filter.namespace
			"_addonNamespace" to cue("\"\\(params.namespace.value)\""),
			"_apps" to call(KubeList, KubeListParams(
				resource = cue("#ApplicationKind"),
				filter = KubeListParamsFilter(
					namespace = cue("_addonNamespace"),
					matchingLabels = As<Map<String, Val<Any?>>>(obj(
						"addons.oam.dev/name" to p("name"),
					)),
				),
			)),
			"_items" to cue("*_apps.\$returns.items | []"),
			"_found" to cue("len(_items) > 0"),
			"output" to obj(
				"installed" to cue("_found"),
				"running" to cue("[if _found if (*_items[0].status.status | \"\") == \"running\" {true}, false][0]"),
				"app" to cue("[if _found {_items[0].metadata.name}, \"\"][0]"),
				"namespace" to cue("_addonNamespace"),
			),
		),
	)),
)
