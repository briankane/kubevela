// expose, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val name = hidden("name")
private val ip = local("ip")
private val svc = local("svc")

/** expose publishes expose. */
fun expose(): String = defineTrait(
	name = "expose",
	description = "Expose port to enable web traffic for your component.",
	params = decl(obj(
		"port" to t.list(t.int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
		"ports" to paramOf(listType(obj(
			"port" to marked(intType).usage("Number of port to expose on the pod's IP address"),
			optional("name") to marked(stringType).usage("Name of the port"),
			"protocol" to marked(oneOf("UDP", "SCTP").default("TCP")).usage("Protocol for port. Must be UDP, TCP, or SCTP"),
			optional("nodePort") to marked(intType).usage("exposed node port. Only Valid when exposeType is NodePort"),
		))).describe("Specify portsyou want customer traffic sent to").optional(),
		"annotations" to paramOf(mapType(stringType)).describe("Specify the annotations of the exposed service"),
		"matchLabels" to paramOf(mapType(stringType)).optional(),
		"type" to t.enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
	)),
	outputs = obj(
		"service" to obj(
			"resource" to service(obj(
				"metadata" to obj(
					"name" to ctx["name"],
					"annotations" to p("annotations"),
				),
				"spec" to obj(
					If(p("matchLabels").isUnset()) to obj(
						"selector" to obj(
							labelAppComponent to ctx["name"],
						),
					),
					If(p("matchLabels").isSet()) to obj(
						"selector" to p("matchLabels"),
					),
					If(p("port").isSet()) to obj(
						If(p("ports").isUnset()) to obj(
							"ports" to listFor(p("port"), { port -> obj(
									"name" to add("port-", strconv.formatInt(port, 10)),
									"port" to port,
									"targetPort" to port,
								) }),
						),
					),
					If(p("ports").isSet()) to obj(
						"ports" to listFor(p("ports"), { port -> obj(
								"port" to port["port"],
								"targetPort" to port["port"],
								If(port["name"].isSet()) to obj(
									"name" to port["name"],
								),
								If(port["name"].isUnset()) to obj(
									name to add("port-", strconv.formatInt(port["port"], 10)),
									"name" to stringType.default(name),
									If(ne(port["protocol"], "TCP")) to obj(
										"name" to add(add(name, "-"), strings.toLower(port["protocol"])),
									),
								),
								If(port["nodePort"].isSet()) to obj(
									If(eq(p("type"), "NodePort")) to obj(
										"nodePort" to port["nodePort"],
									),
								),
								If(port["protocol"].isSet()) to obj(
									"protocol" to port["protocol"],
								),
							) }),
					),
					"type" to p("type"),
				),
			)),
		),
	),
	status = obj(
		Let("svc") to ctx["outputs", "service"],
		Let("ip") to orElse(field(at(svc["status", "loadBalancer", "ingress"], 0), "ip"), ""),
		"healthy" to or(ne(svc["spec", "type"], "LoadBalancer"), ne(ip, "")),
		"message" to firstOf(onlyIf(eq(svc["spec", "type"], "ClusterIP"), fmt("ClusterIP: {}", svc["spec", "clusterIP"])), onlyIf(and(eq(svc["spec", "type"], "LoadBalancer"), ne(ip, "")), fmt("ExternalIP: {}", ip)), onlyIf(eq(svc["spec", "type"], "LoadBalancer"), "ExternalIP: Pending"), ""),
	),
	podDisruptive = false,
	stage = "PostDispatch",
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	),
)
