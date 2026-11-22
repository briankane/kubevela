// vela-app, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

private val application_ = def("Application")
private val applicationKind = def("ApplicationKind")
private val clusterOf = def("ClusterOf")
private val name = def("name")
private val namespace = def("namespace")
private val service = def("service")
private val liveStatus = local("LiveStatus")
private val app = hidden("app")
private val clusters = hidden("clusters")
private val names = hidden("names")
private val ns = hidden("ns")
private val placed = hidden("placed")
private val services = hidden("services")
private val status = hidden("status")
private val c = local("c")
private val n = local("n")
private val p_ = local("p")
private val s = local("s")

/** velaApp publishes vela-app. */
fun velaApp(): String = defineSource(
	name = "vela-app",
	imports = listOf("vela/kube"),
	helpers = obj(
		applicationKind to application(obj()),
		// An Application by name and namespace, as kube.#Get takes it.
		application_ to obj(
			embed() to applicationKind,
			name to stringType,
			namespace to stringType,
			"metadata" to obj(
				"name" to name,
				"namespace" to namespace,
			),
		),
		// The cluster an Application's service entry is placed in, the hub reporting none.
		clusterOf to obj(
			service to anyType,
			"out" to firstOf(each(If(ne(oneOf("").default(service["cluster"]), "")), oneOf("").default(service["cluster"])), "local"),
		),
		// A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus") to all(sourceSchema, obj(
			"storage" to obj(
				"storageTTL" to "1m",
				"onStaleFailure" to "fail",
			),
		)),
	),
	with = listOf(liveStatus),
	description = "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
	schema = obj(
		"name" to stringType,
		"namespace" to stringType,
		"phase" to stringType,
		"healthy" to boolType,
		optional("revision") to stringType,
		optional("workflow") to obj(
			"mode" to stringType,
			"phase" to stringType,
			"suspend" to boolType,
			"terminated" to boolType,
			"finished" to boolType,
			"message" to stringType,
		),
		"components" to listType(stringType),
		"clusters" to listType(stringType),
		"services" to mapType(obj(
			"healthy" to boolType,
			"clusters" to mapType(obj(
				"healthy" to boolType,
				"message" to stringType,
				"namespace" to stringType,
			)),
		)),
	),
	params = decl(obj(
		"name" to t.string().describe("Name of the Application to read"),
		"namespace" to t.string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	)),
	run = obj(
		ns to oneOf(ctx["namespace"]).default(p("namespace")),
		app to call(KubeGet, KubeGetParams(
			resource = As<KubeGetParamsResource>(all(application_, obj(
				name to p("name"),
				namespace to ns,
			))),
		)),
		status to oneOf(obj()).default(app["\$returns"]["status"]),
		services to oneOf(arr()).default(status["services"]),
		placed to arr(
			each(For("s", services), obj(
				"name" to s["name"],
				"cluster" to field(all(clusterOf, obj(
					service to s,
				)), "out"),
				"healthy" to s["healthy"],
				"message" to oneOf("").default(s["message"]),
				"namespace" to oneOf("").default(s["namespace"]),
			)),
		),
		names to arr(
			each(For("n", obj(
				For("p", placed) to obj(
					key(fmt("{}", p_["name"])) to p_["name"],
				),
			)), n),
		),
		clusters to arr(
			each(For("c", obj(
				For("p", placed) to obj(
					key(fmt("{}", p_["cluster"])) to p_["cluster"],
				),
			)), c),
		),
		"output" to obj(
			"name" to p("name"),
			"namespace" to ns,
			"phase" to oneOf("unknown").default(status["status"]),
			"healthy" to and(gt(len(services), 0), eq(len(arr(
				each(clauses(For("s", services), If(not(s["healthy"]))), s),
			)), 0)),
			If(status["latestRevision"].isSet()) to obj(
				"revision" to status["latestRevision"]["name"],
			),
			If(status["workflow"].isSet()) to obj(
				"workflow" to obj(
					"mode" to oneOf("").default(status["workflow"]["mode"]),
					"phase" to oneOf("unknown").default(status["workflow"]["status"]),
					"suspend" to oneOf(false).default(status["workflow"]["suspend"]),
					"terminated" to oneOf(false).default(status["workflow"]["terminated"]),
					"finished" to oneOf(false).default(status["workflow"]["finished"]),
					"message" to oneOf("").default(status["workflow"]["message"]),
				),
			),
			"components" to names,
			"clusters" to clusters,
			"services" to obj(
				For("n", names) to obj(
					key(fmt("{}", n)) to obj(
						"healthy" to eq(len(arr(
							each(clauses(For("p", placed), If(eq(p_["name"], n)), If(not(p_["healthy"]))), p_),
						)), 0),
						"clusters" to obj(
							clauses(For("p", placed), If(eq(p_["name"], n))) to obj(
								key(fmt("{}", p_["cluster"])) to obj(
									"healthy" to p_["healthy"],
									"message" to p_["message"],
									"namespace" to p_["namespace"],
								),
							),
						),
					),
				),
			),
		),
	),
)
