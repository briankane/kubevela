// configmap-local, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val cluster = hidden("cluster")
private val cm = KubeGet.hidden("cm")
private val namespace = hidden("namespace")
private val onSpoke = hidden("onSpoke")

/** configmapLocal publishes configmap-local. */
fun configmapLocal(): String = defineSource(
	name = "configmap-local",
	imports = listOf("vela/kube"),
	description = "Reads a ConfigMap's data from the Application's own namespace on the hub, or, with from: placement, from the cluster being rendered for. Values are strings, as Kubernetes stores them.",
	params = decl(obj(
		"name" to t.string().describe("Name of the ConfigMap"),
		"from" to t.enum("hub", "placement").describe("Where to read it. hub (the default) reads the Application's own namespace on the hub, wherever the component is placed. placement reads the cluster the component is rendered for: on the hub, the Application's own namespace; on another cluster, the namespace the Application's topology placed the component in.").default("hub"),
	)),
	schema = obj(
		"data" to mapType(stringType),
	),
	storage = obj(
		"storageTTL" to "5m",
		"onStaleFailure" to "use-stale",
	),
	run = obj(
		// On a managed cluster, the placement namespace is one the Application's topology deploys
		// to, which the project is permitted to use. On the hub, a placement namespace could be
		// another project's: the read runs as the controller, so it stays in the Application's own.
		onSpoke to and(and(eq(p("from"), "placement"), ne(ctx["cluster"], "local")), ne(ctx["cluster"], "")),
		cluster to firstOf(onlyIf(onSpoke, ctx["cluster"]), "local"),
		namespace to firstOf(onlyIf(onSpoke, ctx["namespace"]), ctx["appNamespace"]),
		cm to call(KubeGet, KubeGetParams(
			cluster = cluster,
			resource = As<KubeGetParamsResource>(configMap(obj(
				"metadata" to obj(
					"name" to p("name"),
					"namespace" to namespace,
				),
			))),
		)),
		"output" to obj(
			"data" to cm.returns().ref["data"],
		),
	),
)
