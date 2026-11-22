// expose, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val name = hidden("name")
private val ip = local("ip")
private val p_ = local("p")
private val svc = local("svc")
private val v_ = local("v")

/** expose publishes expose. */
fun expose(): String = defineTrait(
	name = "expose",
	imports = listOf("strconv", "strings"),
	description = "Expose port to enable web traffic for your component.",
	podDisruptive = false,
	stage = "PostDispatch",
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
	),
	params = decl(obj(
		"port" to t.list(t.int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
		"ports" to paramOf(listType(obj(
			Doc("port") to usage("Number of port to expose on the pod's IP address"),
			"port" to intType,
			Doc(optional("name")) to usage("Name of the port"),
			optional("name") to stringType,
			Doc("protocol") to usage("Protocol for port. Must be UDP, TCP, or SCTP"),
			"protocol" to oneOf("UDP", "SCTP").default("TCP"),
			Doc(optional("nodePort")) to usage("exposed node port. Only Valid when exposeType is NodePort"),
			optional("nodePort") to intType,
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
					If(not(p("matchLabels").isSet())) to obj(
						"selector" to obj(
							labelAppComponent to ctx["name"],
						),
					),
					If(p("matchLabels").isSet()) to obj(
						"selector" to p("matchLabels"),
					),
					Clause("if params.port.value != _|_ if params.ports.value == _|_") to obj(
						"ports" to arr(
							each(For("p", p("port")), obj(
								"name" to cue("\"port-\" + strconv.FormatInt(p, 10)"),
								"port" to p_,
								"targetPort" to p_,
							)),
						),
					),
					If(p("ports").isSet()) to obj(
						"ports" to arr(
							each(For("v", p("ports")), obj(
								"port" to v_["port"],
								"targetPort" to v_["port"],
								If(v_["name"].isSet()) to obj(
									"name" to v_["name"],
								),
								If(not(v_["name"].isSet())) to obj(
									name to cue("\"port-\" + strconv.FormatInt(v.port, 10)"),
									"name" to stringType.default(name),
									If(ne(v_["protocol"], "TCP")) to obj(
										"name" to cue("_name + \"-\" + strings.ToLower(v.protocol)"),
									),
								),
								Clause("if v.nodePort != _|_ if params.type.value == \"NodePort\"") to obj(
									"nodePort" to v_["nodePort"],
								),
								If(v_["protocol"].isSet()) to obj(
									"protocol" to v_["protocol"],
								),
							)),
						),
					),
					"type" to p("type"),
				),
			)),
		),
	),
	status = obj(
		Let("svc") to ctx["outputs"]["service"],
		Let("ip") to cue("[if svc.status.loadBalancer.ingress[0].ip != _|_ {svc.status.loadBalancer.ingress[0].ip}, \"\"][0]"),
		"healthy" to or(ne(svc["spec"]["type"], "LoadBalancer"), ne(ip, "")),
		"message" to cue("""[
	if svc.spec.type == "ClusterIP" {"ClusterIP: \(svc.spec.clusterIP)"},
	if svc.spec.type == "LoadBalancer" && ip != "" {"ExternalIP: \(ip)"},
	if svc.spec.type == "LoadBalancer" {"ExternalIP: Pending"},
	"",
][0]"""),
	),
)
