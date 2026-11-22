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
private val k = local("k")
private val v_ = local("v")

/** pureIngress publishes pure-ingress. */
fun pureIngress(): String = defineTrait(
	name = "pure-ingress",
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		legacy to cue("context.clusterVersion.minor < 19"),
		ingressAPIVersion to cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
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
			"type" to cue("""{
	[string]: int
}"""),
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
		"domain" to rawParam("#Domain & {required: true}"),
		"http" to rawParam("#HTTP"),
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
		Let("host") to cue("[if rules != _|_ if len(rules) > 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
		"message" to cue("""[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]"""),
	),
)
