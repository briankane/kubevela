// vela-env, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

/** velaEnv publishes vela-env. */
fun velaEnv(): String = define(
	kind = "source",
	name = "vela-env",
	imports = listOf("vela/kube"),
	spec = obj(
		"description" to "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
		"schema" to obj(
			"name" to cue("string"),
			"namespace" to cue("string"),
			"managed" to cue("bool"),
			"labels" to cue("""{
	[string]: string
}"""),
			"annotations" to cue("""{
	[string]: string
}"""),
		),
		"storage" to obj(
			"storageTTL" to "5m",
			"onStaleFailure" to "use-stale",
		),
		"params" to decl(obj(
		)),
		"run" to obj(
			"_ns" to call(KubeGet, KubeGetParams(
				resource = KubeGetParamsResource(
					apiVersion = v<String>("v1"),
					kind = v<String>("Namespace"),
					metadata = KubeGetParamsResourceMetadata(
						name = ctx["namespace"],
					),
				),
			)),
			"_labels" to cue("*_ns.\$returns.metadata.labels | {}"),
			"output" to obj(
				"name" to cue("*_labels[\"namespace.oam.dev/env\"] | context.namespace"),
				"namespace" to ctx["namespace"],
				"managed" to cue("[if _labels[\"namespace.oam.dev/env\"] != _|_ {true}, false][0]"),
				"labels" to cue("_labels"),
				"annotations" to cue("*_ns.\$returns.metadata.annotations | {}"),
			),
		),
	),
)
