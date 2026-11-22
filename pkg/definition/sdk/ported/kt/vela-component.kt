// vela-component, generated from its CUE by structured.GenerateSDK.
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
private val cluster = hidden("cluster")
private val matches_ = hidden("matches")
private val named = hidden("named")
private val ns = hidden("ns")
private val services = hidden("services")
private val svc = hidden("svc")
private val traits = hidden("traits")
private val i = local("i")
private val j = local("j")
private val p_ = local("p")
private val s = local("s")
private val t_ = local("t")
private val u = local("u")

/** velaComponent publishes vela-component. */
fun velaComponent(): String = defineSource(
	name = "vela-component",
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
	description = "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.",
	schema = obj(
		"name" to stringType,
		"healthy" to boolType,
		"workloadHealthy" to boolType,
		"message" to stringType,
		"details" to mapType(stringType),
		"cluster" to stringType,
		"namespace" to stringType,
		"traits" to mapType(obj(
			"healthy" to boolType,
			"pending" to boolType,
			"message" to stringType,
			"details" to mapType(stringType),
		)),
	),
	params = decl(obj(
		"app" to t.string().describe("Name of the Application"),
		"component" to t.string().describe("Name of the component within it"),
		"namespace" to t.string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
		"cluster" to t.string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
	)),
	run = obj(
		ns to oneOf(ctx["namespace"]).default(p("namespace")),
		app to call(KubeGet, KubeGetParams(
			resource = As<KubeGetParamsResource>(all(application_, obj(
				name to p("app"),
				namespace to ns,
			))),
		)),
		cluster to oneOf("local").default(p("cluster")),
		services to oneOf(arr()).default(app["\$returns"]["status"]["services"]),
		named to arr(
			each(clauses(For("s", services), If(eq(s["name"], p("component")))), obj(
				"cluster" to field(all(clusterOf, obj(
					service to s,
				)), "out"),
				"svc" to s,
			)),
		),
		matches_ to arr(
			each(clauses(For("p", named), If(eq(p_["cluster"], cluster))), p_),
		),
		"errs" to arr(
			each(If(eq(len(named), 0)), fmt("application {}/{} reports no component {}", ns, p("app"), p("component"))),
			each(If(and(gt(len(named), 0), eq(len(matches_), 0))), add(fmt("component {} of application {}/{} is not placed in cluster {}; it is in: ", p("component"), ns, p("app"), cluster), strings.join(arr(
				each(For("p", named), p_["cluster"]),
			), ", "))),
		),
		svc to firstOf(each(If(gt(len(matches_), 0)), field(at(matches_, 0), "svc")), obj()),
		traits to oneOf(arr()).default(svc["traits"]),
		"output" to obj(
			"name" to p("component"),
			"healthy" to oneOf(false).default(svc["healthy"]),
			"workloadHealthy" to oneOf(false).default(svc["workloadHealthy"]),
			"message" to oneOf("").default(svc["message"]),
			"details" to oneOf(obj()).default(svc["details"]),
			"cluster" to cluster,
			"namespace" to oneOf(ns).default(svc["namespace"]),
			// Keyed by type, so where a component carries two traits of one type the first wins:
			// the guard emits an entry only at the first index of its type.
			"traits" to obj(
				clauses(For("i, t", traits), If(eq(firstOf(each(clauses(For("j, u", traits), If(eq(u["type"], t_["type"]))), j)), i))) to obj(
					key(fmt("{}", t_["type"])) to obj(
						"healthy" to t_["healthy"],
						"pending" to oneOf(false).default(t_["pending"]),
						"message" to oneOf("").default(t_["message"]),
						"details" to oneOf(obj()).default(t_["details"]),
					),
				),
			),
		),
	),
)
