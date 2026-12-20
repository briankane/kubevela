// vela-env, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val labels = hidden("labels")
private val ns = KubeGet.hidden("ns")

/** velaEnv publishes vela-env. */
fun velaEnv(): String = defineSource(
	name = "vela-env",
	imports = listOf("vela/kube"),
	description = "The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
	params = decl(obj(
	)),
	schema = obj(
		"name" to stringType,
		"namespace" to stringType,
		"managed" to boolType,
		"labels" to mapType(stringType),
		"annotations" to mapType(stringType),
	),
	storage = obj(
		"storageTTL" to "5m",
		"onStaleFailure" to "use-stale",
	),
	run = obj(
		ns to call(KubeGet, KubeGetParams(
			resource = As<KubeGetParamsResource>(namespace(obj(
				// The Application's namespace, not the one a component is placed in: the read
				// runs as the controller.
				"metadata" to obj(
					"name" to ctx["appNamespace"],
				),
			))),
		)),
		labels to oneOf(obj()).default(ns.returns().ref["metadata", "labels"]),
		"output" to obj(
			"name" to oneOf(ctx["appNamespace"]).default(at(labels, "namespace.oam.dev/env")),
			"namespace" to ctx["appNamespace"],
			"managed" to firstOf(onlyIf(at(labels, "namespace.oam.dev/env").isSet(), true), false),
			"labels" to labels,
			"annotations" to oneOf(obj()).default(ns.returns().ref["metadata", "annotations"]),
		),
	),
)
