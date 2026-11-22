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
private val k = local("k")
private val lb = local("lb")
private val rules = local("rules")
private val v_ = local("v")

/** pureIngress publishes pure-ingress. */
fun pureIngress(): String = defineTrait(
	name = "pure-ingress",
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		legacy to lt(ctx["clusterVersion"]["minor"], 19),
		ingressAPIVersion to firstOf(each(If(legacy), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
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
		domain to all(parameterSchema, obj(
			"type" to stringType,
			"description" to "Specify the domain you want to expose",
		)),
		http to all(parameterSchema, obj(
			"type" to mapType(intType),
			"required" to true,
			"description" to "Specify the mapping relationship between the http path and the workload port",
		)),
	),
	description = "Enable public web traffic for the component without creating a Service.",
	labels = obj(
		"ui-hidden" to "true",
		"deprecated" to "true",
	),
	podDisruptive = false,
	appliesTo = arr(
		"*",
	),
	conflictsWith = arr(),
	workloadRefPath = "",
	params = decl(obj(
		"domain" to all(domain, obj(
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
								"paths" to arr(
									each(For("k, v", p("http")), obj(
										"path" to k,
										If(not(legacy)) to obj(
											"pathType" to "ImplementationSpecific",
										),
										"backend" to all(backend, obj(
											service to ctx["name"],
											port to v_,
										)),
									)),
								),
							),
						),
					),
				),
			),
		),
	),
	status = obj(
		Let("lb") to ctx["outputs"]["ingress"]["status"]["loadBalancer"],
		Let("rules") to ctx["outputs"]["ingress"]["spec"]["rules"],
		Let("host") to firstOf(each(clauses(If(rules.isSet()), If(gt(len(rules), 0)), If(field(at(rules, 0), "host").isSet())), field(at(rules, 0), "host")), ""),
		"message" to firstOf(each(If(not(lb["ingress"].isSet())), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx["appName"]), " --route'\n")), each(clauses(If(lb["ingress"].isSet()), If(gt(len(lb["ingress"]), 0)), If(field(at(lb["ingress"], 0), "ip").isSet())), add(add(add("Visiting URL: ", host), ", IP: "), field(at(lb["ingress"], 0), "ip"))), each(clauses(If(lb["ingress"].isSet()), If(gt(len(lb["ingress"]), 0))), add("Visiting URL: ", host))),
	),
)
