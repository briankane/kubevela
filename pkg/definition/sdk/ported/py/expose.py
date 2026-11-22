"""expose, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, integer, list_of
from vela_definitions.define import (Doc, If, LABEL_APP_COMPONENT, Let, add, and_, at, context, decl, eq, field,
                                     first_of, hidden, int_type, list_for, list_type, local, map_type, ne, not_, one_of,
                                     only_if, optional, or_, or_else, param_of, param_refs, string_type, usage)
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
	podDisruptive=False,
	stage="PostDispatch",
	appliesTo=[
		"deployments.apps",
		"statefulsets.apps",
	],
	params=decl({
		"port": list_of(integer()).describe("Deprecated, the old way to specify the exposion ports").optional(),
		"ports": param_of(list_type({
	Doc("port"): usage("Number of port to expose on the pod's IP address"),
	"port": int_type,
	Doc(optional("name")): usage("Name of the port"),
	optional("name"): string_type,
	Doc("protocol"): usage("Protocol for port. Must be UDP, TCP, or SCTP"),
	"protocol": one_of("UDP", "SCTP").default("TCP"),
	Doc(optional("nodePort")): usage("exposed node port. Only Valid when exposeType is NodePort"),
	optional("nodePort"): int_type,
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
					If(not_(p.matchLabels.is_set())): {
						"selector": {
							LABEL_APP_COMPONENT: ctx.name,
						},
					},
					If(p.matchLabels.is_set()): {
						"selector": p.matchLabels,
					},
					If(p.port.is_set()): {
						If(not_(p.ports.is_set())): {
							"ports": [
								list_for(p.port, lambda p_: {
										"name": add("port-", strconv.format_int(p_, 10)),
										"port": p_,
										"targetPort": p_,
									}),
							],
						},
					},
					If(p.ports.is_set()): {
						"ports": [
							list_for(p.ports, lambda v: {
									"port": v.port,
									"targetPort": v.port,
									If(v.name.is_set()): {
										"name": v.name,
									},
									If(not_(v.name.is_set())): {
										name: add("port-", strconv.format_int(v.port, 10)),
										"name": string_type.default(name),
										If(ne(v.protocol, "TCP")): {
											"name": add(add(name, "-"), strings.to_lower(v.protocol)),
										},
									},
									If(v.nodePort.is_set()): {
										If(eq(p.type, "NodePort")): {
											"nodePort": v.nodePort,
										},
									},
									If(v.protocol.is_set()): {
										"protocol": v.protocol,
									},
								}),
						],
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
))
