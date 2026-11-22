// expose, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** expose publishes expose. */
fun expose(): String = define(
	kind = "trait",
	name = "expose",
	imports = listOf("strconv", "strings"),
	spec = obj(
		"description" to "Expose port to enable web traffic for your component.",
		"podDisruptive" to false,
		"stage" to "PostDispatch",
		"appliesTo" to arr(
			"deployments.apps",
			"statefulsets.apps",
		),
		"params" to decl(obj(
			"port" to t.list(t.int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
			"ports" to t.cue("""[...{
	// +usage=Number of port to expose on the pod's IP address
	port: int
	// +usage=Name of the port
	name?: string
	// +usage=Protocol for port. Must be UDP, TCP, or SCTP
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=exposed node port. Only Valid when exposeType is NodePort
	nodePort?: int
}]""").describe("Specify portsyou want customer traffic sent to").optional(),
			"annotations" to t.cue("""{
	[string]: string
}""").describe("Specify the annotations of the exposed service"),
			"matchLabels" to t.cue("""{
	[string]: string
}""").optional(),
			"type" to t.enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
		)),
		"outputs" to obj(
			"service" to obj(
				"resource" to obj(
					"apiVersion" to "v1",
					"kind" to "Service",
					"metadata" to obj(
						"name" to ctx["name"],
						"annotations" to p("annotations"),
					),
					"spec" to obj(
						If(not(p("matchLabels").isSet())) to obj(
							"selector" to obj(
								"app.oam.dev/component" to ctx["name"],
							),
						),
						If(p("matchLabels").isSet()) to obj(
							"selector" to p("matchLabels"),
						),
						Clause("if params.port.value != _|_ if params.ports.value == _|_") to obj(
							"ports" to arr(
								each(For("p", p("port")), obj(
									"name" to cue("\"port-\" + strconv.FormatInt(p, 10)"),
									"port" to cue("p"),
									"targetPort" to cue("p"),
								)),
							),
						),
						If(p("ports").isSet()) to obj(
							"ports" to arr(
								each(For("v", p("ports")), obj(
									"port" to cue("v.port"),
									"targetPort" to cue("v.port"),
									If(cue("v.name").isSet()) to obj(
										"name" to cue("v.name"),
									),
									If(not(cue("v.name").isSet())) to obj(
										"_name" to cue("\"port-\" + strconv.FormatInt(v.port, 10)"),
										"name" to cue("*_name | string"),
										If(ne(cue("v.protocol"), "TCP")) to obj(
											"name" to cue("_name + \"-\" + strings.ToLower(v.protocol)"),
										),
									),
									Clause("if v.nodePort != _|_ if params.type.value == \"NodePort\"") to obj(
										"nodePort" to cue("v.nodePort"),
									),
									If(cue("v.protocol").isSet()) to obj(
										"protocol" to cue("v.protocol"),
									),
								)),
							),
						),
						"type" to p("type"),
					),
				),
			),
		),
		"status" to obj(
			Let("svc") to ctx["outputs"]["service"],
			Let("ip") to cue("[if svc.status.loadBalancer.ingress[0].ip != _|_ {svc.status.loadBalancer.ingress[0].ip}, \"\"][0]"),
			"healthy" to or(ne(cue("svc.spec.type"), "LoadBalancer"), ne(cue("ip"), "")),
			"message" to cue("""[
	if svc.spec.type == "ClusterIP" {"ClusterIP: \(svc.spec.clusterIP)"},
	if svc.spec.type == "LoadBalancer" && ip != "" {"ExternalIP: \(ip)"},
	if svc.spec.type == "LoadBalancer" {"ExternalIP: Pending"},
	"",
][0]"""),
		),
	),
)
