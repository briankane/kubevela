// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** collectServiceEndpoints publishes collect-service-endpoints. */
fun collectServiceEndpoints(): String = define(
	kind = "workflow-step",
	name = "collect-service-endpoints",
	imports = listOf("strconv", "vela/builtin", "vela/query"),
	spec = obj(
		"description" to "Collect service endpoints for the application.",
		"category" to "Application Delivery",
		"params" to decl(obj(
			"name" to t.string().describe("Specify the name of the application").defaultCue("context.name"),
			"namespace" to t.string().describe("Specify the namespace of the application").defaultCue("context.namespace"),
			"components" to t.list(t.string()).describe("Filter the component of the endpoints").optional(),
			"port" to t.int().describe("Filter the port of the endpoints").optional(),
			"portName" to t.string().describe("Filter the port name of the endpoints").optional(),
			"outer" to t.bool().describe("Filter the endpoint that are only outer").optional(),
			"protocal" to t.enum("http", "https").describe("The protocal of endpoint url").default("http"),
		)),
		"run" to obj(
			"collect" to all(cue("query.#CollectServiceEndpoints"), obj(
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
				"eps_port_name_filtered" to cue("*[] | [...]"),
				If(not(p("portName").isSet())) to obj(
					"eps_port_name_filtered" to cue("collect.\$returns.list"),
				),
				If(p("portName").isSet()) to obj(
					"eps_port_name_filtered" to cue("[for ep in collect.\$returns.list if params.portName.value == ep.endpoint.portName {ep}]"),
				),
				"eps_port_filtered" to cue("*[] | [...]"),
				If(not(p("port").isSet())) to obj(
					"eps_port_filtered" to cue("eps_port_name_filtered"),
				),
				If(p("port").isSet()) to obj(
					"eps_port_filtered" to cue("[for ep in eps_port_name_filtered if params.port.value == ep.endpoint.port {ep}]"),
				),
				"eps" to cue("eps_port_filtered"),
				"endpoints" to cue("*[] | [...]"),
				If(p("outer").isSet()) to obj(
					"tmps" to cue("""[for ep in eps {
	ep
	if ep.endpoint.inner == _|_ {
		outer: true
	}
	if ep.endpoint.inner != _|_ {
		outer: !ep.endpoint.inner
	}
}]"""),
					"endpoints" to cue("[for ep in tmps if (!params.outer.value || ep.outer) {ep}]"),
				),
				If(not(p("outer").isSet())) to obj(
					"endpoints" to cue("eps_port_filtered"),
				),
			),
			"wait" to call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
				`continue` = cue("len(outputs.endpoints) > 0"),
			)),
			"value" to obj(
				If(cue("len(outputs.endpoints) > 0")) to obj(
					"endpoint" to cue("outputs.endpoints[0].endpoint"),
					"_portStr" to cue("strconv.FormatInt(endpoint.port, 10)"),
					"url" to cue("\"\\(params.protocal.value)://\\(endpoint.host):\\(_portStr)\""),
				),
			),
		),
	),
)
