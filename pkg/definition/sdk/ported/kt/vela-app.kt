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
private val app = KubeGet.hidden("app")
private val clusters = hidden("clusters")
private val names = hidden("names")
private val ns = hidden("ns")
private val placed = hidden("placed")
private val services = hidden("services")
private val status = hidden("status")

/** velaApp publishes vela-app. */
fun velaApp(): String = defineSource(
	name = "vela-app",
	imports = listOf("vela/kube"),
	helpers = obj(
		applicationKind to application(obj()),
		// An Application by name and namespace, as kube.#Get takes it.
		application_ to obj(
			spread(applicationKind),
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
			"out" to firstOf(onlyIf(ne(oneOf("").default(service["cluster"]), ""), oneOf("").default(service["cluster"])), "local"),
		),
		// A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus") to sourceSchema.with(obj(
			"storage" to obj(
				"storageTTL" to "1m",
				"onStaleFailure" to "fail",
			),
		)),
	),
	with = listOf(liveStatus),
	description = "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
	params = decl(obj(
		"name" to t.string().describe("Name of the Application to read"),
		"namespace" to t.string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
	)),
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
	run = obj(
		ns to oneOf(ctx["namespace"]).default(p("namespace")),
		app to call(KubeGet, KubeGetParams(
			resource = As<KubeGetParamsResource>(application_.with(obj(
				name to p("name"),
				namespace to ns,
			))),
		)),
		status to oneOf(obj()).default(app.returns().ref["status"]),
		services to oneOf(arr()).default(status["services"]),
		placed to listFor(services, { service2 -> obj(
				"name" to service2["name"],
				"cluster" to field(clusterOf.with(obj(
					service to service2,
				)), "out"),
				"healthy" to service2["healthy"],
				"message" to oneOf("").default(service2["message"]),
				"namespace" to oneOf("").default(service2["namespace"]),
			) }),
		names to listFor(obj(
			spread(objFor(placed, { placed2 -> obj(
					key(fmt("{}", placed2["name"])) to placed2["name"],
				) })),
		), { item -> item }),
		clusters to listFor(obj(
			spread(objFor(placed, { placed2 -> obj(
					key(fmt("{}", placed2["cluster"])) to placed2["cluster"],
				) })),
		), { item -> item }),
		"output" to obj(
			"name" to p("name"),
			"namespace" to ns,
			"phase" to oneOf("unknown").default(status["status"]),
			"healthy" to and(gt(len(services), 0), eq(len(listFor(services, { service2 -> onlyIf(not(service2["healthy"]), service2) })), 0)),
			If(status["latestRevision"].isSet()) to obj(
				"revision" to status["latestRevision", "name"],
			),
			If(status["workflow"].isSet()) to obj(
				"workflow" to obj(
					"mode" to oneOf("").default(status["workflow", "mode"]),
					"phase" to oneOf("unknown").default(status["workflow", "status"]),
					"suspend" to oneOf(false).default(status["workflow", "suspend"]),
					"terminated" to oneOf(false).default(status["workflow", "terminated"]),
					"finished" to oneOf(false).default(status["workflow", "finished"]),
					"message" to oneOf("").default(status["workflow", "message"]),
				),
			),
			"components" to names,
			"clusters" to clusters,
			"services" to obj(
				spread(objFor(names, { name2 -> obj(
						key(fmt("{}", name2)) to obj(
							"healthy" to eq(len(listFor(placed, { placed2 -> onlyIf(eq(placed2["name"], name2), onlyIf(not(placed2["healthy"]), placed2)) })), 0),
							"clusters" to obj(
								spread(objFor(placed, { placed2 -> onlyIf(eq(placed2["name"], name2), obj(
										key(fmt("{}", placed2["cluster"])) to obj(
											"healthy" to placed2["healthy"],
											"message" to placed2["message"],
											"namespace" to placed2["namespace"],
										),
									)) })),
							),
						),
					) })),
			),
		),
	),
)
