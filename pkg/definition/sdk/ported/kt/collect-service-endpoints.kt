// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val portStr = hidden("portStr")
private val collect = QueryCollectServiceEndpoints.result("collect")
private val endpoint = local("endpoint")
private val eps = local("eps")
private val eps_port_filtered = local("eps_port_filtered")
private val eps_port_name_filtered = local("eps_port_name_filtered")
private val outputs = local("outputs")
private val tmps = local("tmps")

/** collectServiceEndpoints publishes collect-service-endpoints. */
fun collectServiceEndpoints(): String = defineWorkflowStep(
	name = "collect-service-endpoints",
	imports = listOf("vela/builtin", "vela/query"),
	description = "Collect service endpoints for the application.",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the application").defaultFrom(ctx["name"]),
		"namespace" to t.string().describe("Specify the namespace of the application").defaultFrom(ctx["namespace"]),
		"components" to t.list(t.string()).describe("Filter the component of the endpoints").optional(),
		"port" to t.int().describe("Filter the port of the endpoints").optional(),
		"portName" to t.string().describe("Filter the port name of the endpoints").optional(),
		"outer" to t.bool().describe("Filter the endpoint that are only outer").optional(),
		"protocal" to t.enum("http", "https").describe("The protocal of endpoint url").default("http"),
	)),
	category = "Application Delivery",
	idempotent = true,
	run = obj(
		"collect" to QueryCollectServiceEndpoints.callWith(obj(
			"app" to obj(
				"name" to p("name"),
				"namespace" to p("namespace"),
				"filter" to obj(
					If(p("components").isSet()) to obj(
						"components" to p("components"),
					),
				),
			),
		)),
		"outputs" to obj(
			"eps_port_name_filtered" to oneOf(listType(anyType)).default(arr()),
			If(p("portName").isUnset()) to obj(
				"eps_port_name_filtered" to collect.returns().list,
			),
			If(p("portName").isSet()) to obj(
				"eps_port_name_filtered" to listFor(collect.returns().list, { item -> onlyIf(eq(p("portName"), item["endpoint", "portName"]), item) }),
			),
			"eps_port_filtered" to oneOf(listType(anyType)).default(arr()),
			If(p("port").isUnset()) to obj(
				"eps_port_filtered" to eps_port_name_filtered,
			),
			If(p("port").isSet()) to obj(
				"eps_port_filtered" to listFor(eps_port_name_filtered, { epsPortNameFiltered -> onlyIf(eq(p("port"), epsPortNameFiltered["endpoint", "port"]), epsPortNameFiltered) }),
			),
			"eps" to eps_port_filtered,
			"endpoints" to oneOf(listType(anyType)).default(arr()),
			If(p("outer").isSet()) to obj(
				"tmps" to listFor(eps, { ep -> obj(
						spread(ep),
						If(ep["endpoint", "inner"].isUnset()) to obj(
							"outer" to true,
						),
						If(ep["endpoint", "inner"].isSet()) to obj(
							"outer" to not(ep["endpoint", "inner"]),
						),
					) }),
				"endpoints" to listFor(tmps, { tmp -> onlyIf(or(not(p("outer")), tmp["outer"]), tmp) }),
			),
			If(p("outer").isUnset()) to obj(
				"endpoints" to eps_port_filtered,
			),
		),
		"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
			`continue` = As<Boolean>(gt(len(outputs["endpoints"]), 0)),
		)),
		"value" to obj(
			If(gt(len(outputs["endpoints"]), 0)) to obj(
				"endpoint" to field(at(outputs["endpoints"], 0), "endpoint"),
				portStr to strconv.formatInt(endpoint["port"], 10),
				"url" to fmt("{}://{}:{}", p("protocal"), endpoint["host"], portStr),
			),
		),
	),
)
