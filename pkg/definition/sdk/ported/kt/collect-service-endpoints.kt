// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val portStr = hidden("portStr")
private val collect = local("collect")
private val endpoint = local("endpoint")
private val ep = local("ep")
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
	category = "Application Delivery",
	params = decl(obj(
		"name" to t.string().describe("Specify the name of the application").defaultFrom(ctx["name"]),
		"namespace" to t.string().describe("Specify the namespace of the application").defaultFrom(ctx["namespace"]),
		"components" to t.list(t.string()).describe("Filter the component of the endpoints").optional(),
		"port" to t.int().describe("Filter the port of the endpoints").optional(),
		"portName" to t.string().describe("Filter the port name of the endpoints").optional(),
		"outer" to t.bool().describe("Filter the endpoint that are only outer").optional(),
		"protocal" to t.enum("http", "https").describe("The protocal of endpoint url").default("http"),
	)),
	run = obj(
		"collect" to all(QueryCollectServiceEndpoints, obj(
			"\$params" to obj(
				"app" to obj(
					"name" to p("name"),
					"namespace" to p("namespace"),
					"filter" to obj(
						If(p("components").isSet()) to obj(
							"components" to p("components"),
						),
					),
				),
			),
		)),
		"outputs" to obj(
			"eps_port_name_filtered" to oneOf(listType(anyType)).default(arr()),
			If(not(p("portName").isSet())) to obj(
				"eps_port_name_filtered" to collect["\$returns"]["list"],
			),
			If(p("portName").isSet()) to obj(
				"eps_port_name_filtered" to arr(
					each(clauses(For("ep", collect["\$returns"]["list"]), If(eq(p("portName"), ep["endpoint"]["portName"]))), ep),
				),
			),
			"eps_port_filtered" to oneOf(listType(anyType)).default(arr()),
			If(not(p("port").isSet())) to obj(
				"eps_port_filtered" to eps_port_name_filtered,
			),
			If(p("port").isSet()) to obj(
				"eps_port_filtered" to arr(
					each(clauses(For("ep", eps_port_name_filtered), If(eq(p("port"), ep["endpoint"]["port"]))), ep),
				),
			),
			"eps" to eps_port_filtered,
			"endpoints" to oneOf(listType(anyType)).default(arr()),
			If(p("outer").isSet()) to obj(
				"tmps" to arr(
					each(For("ep", eps), obj(
						embed() to ep,
						If(not(ep["endpoint"]["inner"].isSet())) to obj(
							"outer" to true,
						),
						If(ep["endpoint"]["inner"].isSet()) to obj(
							"outer" to not(ep["endpoint"]["inner"]),
						),
					)),
				),
				"endpoints" to arr(
					each(clauses(For("ep", tmps), If(or(not(p("outer")), ep["outer"]))), ep),
				),
			),
			If(not(p("outer").isSet())) to obj(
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
