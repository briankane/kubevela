"""expose, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, integer, list_of
from vela_definitions.define import (If, LABEL_APP_COMPONENT, Let, add, and_, at, context, decl, eq, field, first_of,
                                     hidden, int_type, list_for, list_type, local, map_type, marked, ne, one_of,
                                     only_if, optional, or_, or_else, param_of, param_refs, string_type)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import service
from vela_definitions.stdlib import strconv, strings

p = param_refs()
ctx = context()
name = hidden("name")
ip = local("ip")
svc = local("svc")

print(define_trait(
	"expose",
	description="Expose port to enable web traffic for your component.",
	params=decl({
		"port": list_of(integer()).describe("Deprecated, the old way to specify the exposion ports").optional(),
		"ports": param_of(list_type({
	"port": marked(int_type).usage("Number of port to expose on the pod's IP address"),
	optional("name"): marked(string_type).usage("Name of the port"),
	"protocol": marked(one_of("UDP", "SCTP").default("TCP")).usage("Protocol for port. Must be UDP, TCP, or SCTP"),
	optional("nodePort"): marked(int_type).usage("exposed node port. Only Valid when exposeType is NodePort"),
})).describe("Specify portsyou want customer traffic sent to").optional(),
		"annotations": param_of(map_type(string_type)).describe("Specify the annotations of the exposed service"),
		"matchLabels": param_of(map_type(string_type)).optional(),
		"type": enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
	}),
	outputs={
		"service": {
			"resource": service({
				"metadata": {
					"name": ctx.name,
					"annotations": p.annotations,
				},
				"spec": {
					If(p.matchLabels.is_unset()): {
						"selector": {
							LABEL_APP_COMPONENT: ctx.name,
						},
					},
					If(p.matchLabels.is_set()): {
						"selector": p.matchLabels,
					},
					If(p.port.is_set()): {
						If(p.ports.is_unset()): {
							"ports": list_for(p.port, lambda port2: {
									"name": add("port-", strconv.format_int(port2, 10)),
									"port": port2,
									"targetPort": port2,
								}),
						},
					},
					If(p.ports.is_set()): {
						"ports": list_for(p.ports, lambda port2: {
								"port": port2.port,
								"targetPort": port2.port,
								If(port2.name.is_set()): {
									"name": port2.name,
								},
								If(port2.name.is_unset()): {
									name: add("port-", strconv.format_int(port2.port, 10)),
									"name": string_type.default(name),
									If(ne(port2.protocol, "TCP")): {
										"name": add(add(name, "-"), strings.to_lower(port2.protocol)),
									},
								},
								If(port2.nodePort.is_set()): {
									If(eq(p.type, "NodePort")): {
										"nodePort": port2.nodePort,
									},
								},
								If(port2.protocol.is_set()): {
									"protocol": port2.protocol,
								},
							}),
					},
					"type": p.type,
				},
			}),
		},
	},
	status={
		Let("svc"): ctx.outputs.service,
		Let("ip"): or_else(field(at(svc.status.loadBalancer.ingress, 0), "ip"), ""),
		"healthy": or_(ne(svc.spec.type, "LoadBalancer"), ne(ip, "")),
		"message": first_of(only_if(eq(svc.spec.type, "ClusterIP"), fmt("ClusterIP: {}", svc.spec.clusterIP)), only_if(and_(eq(svc.spec.type, "LoadBalancer"), ne(ip, "")), fmt("ExternalIP: {}", ip)), only_if(eq(svc.spec.type, "LoadBalancer"), "ExternalIP: Pending"), ""),
	},
	podDisruptive=False,
	stage="PostDispatch",
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
	],
))
