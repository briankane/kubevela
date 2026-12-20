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
private val annos = hidden("annos")
private val app = KubeGet.hidden("app")
private val clusters = hidden("clusters")
private val labels = hidden("labels")
private val names = hidden("names")
private val ns = hidden("ns")
private val placed = hidden("placed")
private val placedByName = hidden("placedByName")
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
	description = "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in; for a crate's Application, the crate version, the registry, range and revision it was read at, which of its lines installed and the definition module each line was read from. It reads the Application's status, and a crate Application's labels and annotations; never its spec.",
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
		optional("crate") to obj(
			"name" to stringType,
			"version" to stringType,
			"lines" to mapType(boolType),
			"lineSources" to mapType(obj(
				"name" to stringType,
				"version" to stringType,
				optional("registry") to stringType,
				optional("range") to stringType,
				optional("revision") to stringType,
			)),
			optional("origin") to obj(
				"name" to stringType,
				"version" to stringType,
				optional("registry") to stringType,
				optional("range") to stringType,
				optional("revision") to stringType,
			),
		),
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
		// The consuming Application's namespace, not the one its component is placed in.
		ns to oneOf(ctx["appNamespace"]).default(p("namespace")),
		app to call(KubeGet, KubeGetParams(
			resource = As<KubeGetParamsResource>(application_.with(obj(
				name to p("name"),
				namespace to ns,
			))),
		)),
		status to oneOf(obj()).default(app.returns().ref["status"]),
		labels to oneOf(obj()).default(app.returns().ref["metadata", "labels"]),
		annos to oneOf(obj()).default(app.returns().ref["metadata", "annotations"]),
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
		// Each component's placements in order, keyed by name and then position, so a
		// component's are found without scanning every placement.
		placedByName to obj(
			spread(objForKV(placed, { key_, placed2 -> obj(
					key(fmt("{}", placed2["name"])) to obj(
						key(fmt("{}", key_)) to placed2,
					),
				) })),
		),
		names to listForKV(placedByName, { key_, placedByName2 -> key_ }),
		// Keyed to true, not to p.cluster: a key every placement in a cluster sets to a
		// computed value costs the evaluator quadratic time in their number.
		clusters to listForKV(obj(
			spread(objFor(placed, { placed2 -> obj(
					key(fmt("{}", placed2["cluster"])) to true,
				) })),
		), { key_, item -> key_ }),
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
			If(at(labels, "definition.oam.dev/crate").isSet()) to obj(
				"crate" to obj(
					"name" to at(labels, "definition.oam.dev/crate"),
					// definition.oam.dev/crate-version is 1.12.0-alpha.3's spelling of
					// crates.oam.dev/version, read until v1.13.
					"version" to firstOf(onlyIf(at(annos, "crates.oam.dev/version").isSet(), at(annos, "crates.oam.dev/version")), onlyIf(at(annos, "definition.oam.dev/crate-version").isSet(), at(annos, "definition.oam.dev/crate-version")), ""),
					"lines" to firstOf(onlyIf(at(annos, "crates.oam.dev/lines").isSet(), json.unmarshal(at(annos, "crates.oam.dev/lines"))), obj()),
					"lineSources" to firstOf(onlyIf(at(annos, "crates.oam.dev/line-sources").isSet(), json.unmarshal(at(annos, "crates.oam.dev/line-sources"))), obj()),
					If(at(annos, "crates.oam.dev/origin").isSet()) to obj(
						"origin" to json.unmarshal(at(annos, "crates.oam.dev/origin")),
					),
				),
			),
			"components" to names,
			"clusters" to clusters,
			"services" to obj(
				spread(objForKV(placedByName, { key_, placedByName2 -> obj(
						key(fmt("{}", key_)) to obj(
							"healthy" to eq(len(listForKV(placedByName2, { key2, placedByName22 -> onlyIf(not(placedByName22["healthy"]), placedByName22) })), 0),
							"clusters" to obj(
								spread(objForKV(placedByName2, { key2, placedByName22 -> obj(
										key(fmt("{}", placedByName22["cluster"])) to obj(
											"healthy" to placedByName22["healthy"],
											"message" to placedByName22["message"],
											"namespace" to placedByName22["namespace"],
										),
									) })),
							),
						),
					) })),
			),
		),
	),
)
