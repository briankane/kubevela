// pure-ingress, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** pureIngress publishes pure-ingress. */
fun pureIngress(): String = define(
	kind = "trait",
	name = "pure-ingress",
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		"#Legacy" to cue("context.clusterVersion.minor < 19"),
		"#IngressAPIVersion" to cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		"#Backend" to obj(
			"#service" to cue("string"),
			"#port" to cue("int"),
			If(cue("#Legacy")) to obj(
				"serviceName" to cue("#service"),
				"servicePort" to cue("#port"),
			),
			If(not(cue("#Legacy"))) to obj(
				"service" to obj(
					"name" to cue("#service"),
					"port" to obj(
						"number" to cue("#port"),
					),
				),
			),
		),
		"#Domain" to all(cue("definition.#Parameter"), obj(
			"type" to cue("string"),
			"description" to "Specify the domain you want to expose",
		)),
		"#HTTP" to all(cue("definition.#Parameter"), obj(
			"type" to cue("""{
	[string]: int
}"""),
			"required" to true,
			"description" to "Specify the mapping relationship between the http path and the workload port",
		)),
	),
	spec = obj(
		"description" to "Enable public web traffic for the component without creating a Service.",
		"labels" to obj(
			"ui-hidden" to "true",
			"deprecated" to "true",
		),
		"podDisruptive" to false,
		"appliesTo" to arr(
			"*",
		),
		"conflictsWith" to arr(),
		"workloadRefPath" to "",
		"params" to decl(obj(
			"domain" to rawParam("#Domain & {required: true}"),
			"http" to rawParam("#HTTP"),
		)),
		"outputs" to obj(
			"ingress" to obj(
				"resource" to obj(
					"apiVersion" to cue("#IngressAPIVersion"),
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
											"path" to cue("k"),
											If(not(cue("#Legacy"))) to obj(
												"pathType" to "ImplementationSpecific",
											),
											"backend" to all(cue("#Backend"), obj(
												"#service" to ctx["name"],
												"#port" to cue("v"),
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
		"status" to obj(
			Let("lb") to ctx["outputs"]["ingress"]["status"]["loadBalancer"],
			Let("rules") to ctx["outputs"]["ingress"]["spec"]["rules"],
			Let("host") to cue("[if rules != _|_ if len(rules) > 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
			"message" to cue("""[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]"""),
		),
	),
)
