// pure-ingress, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val backend = def("Backend")
private val domain = def("Domain")
private val http = def("HTTP")
private val ingressAPIVersion = def("IngressAPIVersion")
private val legacy = def("Legacy")
private val port = def("port")
private val service = def("service")
private val host = local("host")
private val lb = local("lb")
private val rules = local("rules")

/** pureIngress publishes pure-ingress. */
fun pureIngress(): String = defineTrait(
	name = "pure-ingress",
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		legacy to lt(ctx["clusterVersion", "minor"], 19),
		ingressAPIVersion to firstOf(onlyIf(legacy, "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		backend to obj(
			service to stringType,
			port to intType,
			If(legacy) to obj(
				"serviceName" to service,
				"servicePort" to port,
			),
			If(not(legacy)) to obj(
				"service" to obj(
					"name" to service,
					"port" to obj(
						"number" to port,
					),
				),
			),
		),
		domain to parameterSchema.with(obj(
			"type" to stringType,
			"description" to "Specify the domain you want to expose",
		)),
		http to parameterSchema.with(obj(
			"type" to mapType(intType),
			"required" to true,
			"description" to "Specify the mapping relationship between the http path and the workload port",
		)),
	),
	description = "Enable public web traffic for the component without creating a Service.",
	labels = obj(
		"ui-hidden" to "true",
		"definition.oam.dev/deprecated" to "true",
		"definition.oam.dev/permit-deprecated-usage" to "true",
	),
	params = decl(obj(
		"domain" to domain.with(obj(
			"required" to true,
		)),
		"http" to http,
	)),
	outputs = obj(
		"ingress" to obj(
			"resource" to obj(
				"apiVersion" to ingressAPIVersion,
				"kind" to "Ingress",
				"metadata" to obj(
					"name" to ctx["name"],
				),
				"spec" to obj(
					"rules" to arr(
						obj(
							"host" to p("domain"),
							"http" to obj(
								"paths" to listForKV(p("http"), { key_, http2 -> obj(
										"path" to key_,
										If(not(legacy)) to obj(
											"pathType" to "ImplementationSpecific",
										),
										"backend" to backend.with(obj(
											service to ctx["name"],
											port to http2,
										)),
									) }),
							),
						),
					),
				),
			),
		),
	),
	status = obj(
		Let("lb") to ctx["outputs", "ingress", "status", "loadBalancer"],
		Let("rules") to ctx["outputs", "ingress", "spec", "rules"],
		Let("host") to firstOf(onlyIf(rules.isSet(), onlyIf(gt(len(rules), 0), onlyIf(field(at(rules, 0), "host").isSet(), field(at(rules, 0), "host")))), ""),
		"message" to firstOf(onlyIf(lb["ingress"].isUnset(), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx["appName"]), " --route'\n")), onlyIf(lb["ingress"].isSet(), onlyIf(gt(len(lb["ingress"]), 0), onlyIf(field(at(lb["ingress"], 0), "ip").isSet(), add(add(add("Visiting URL: ", host), ", IP: "), field(at(lb["ingress"], 0), "ip"))))), onlyIf(lb["ingress"].isSet(), onlyIf(gt(len(lb["ingress"]), 0), add("Visiting URL: ", host)))),
	),
	podDisruptive = false,
	appliesTo = arr(
		"*",
	),
	conflictsWith = arr(),
	workloadRefPath = "",
)
