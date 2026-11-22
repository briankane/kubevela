"""expose, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, LABEL_APP_COMPONENT, Let, NULL, add, all_of, and_, call,
                                     context, cue, decl, each, eq, first_of, hidden, int_type, list_type, local,
                                     map_type, ne, not_, one_of, optional, or_, param_of, param_refs, raw_param,
                                     string_type, usage)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import service
from vela_definitions.stdlib import strconv, strings

p = param_refs()
ctx = context()
name = hidden("name")
ip = local("ip")
p_ = local("p")
svc = local("svc")
v = local("v")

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
					Clause("if params.port.value != _|_ if params.ports.value == _|_"): {
						"ports": [
							each(For("p", p.port), {
								"name": add("port-", strconv.format_int(p_, 10)),
								"port": p_,
								"targetPort": p_,
							}),
						],
					},
					If(p.ports.is_set()): {
						"ports": [
							each(For("v", p.ports), {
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
								Clause("if v.nodePort != _|_ if params.type.value == \"NodePort\""): {
									"nodePort": v.nodePort,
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
		Let("ip"): first_of(each(If(cue("svc.status.loadBalancer.ingress[0].ip").is_set()), cue("svc.status.loadBalancer.ingress[0].ip")), ""),
		"healthy": or_(ne(svc.spec.type, "LoadBalancer"), ne(ip, "")),
		"message": first_of(each(If(eq(svc.spec.type, "ClusterIP")), fmt("ClusterIP: {}", svc.spec.clusterIP)), each(If(and_(eq(svc.spec.type, "LoadBalancer"), ne(ip, ""))), fmt("ExternalIP: {}", ip)), each(If(eq(svc.spec.type, "LoadBalancer")), "ExternalIP: Pending"), ""),
	},
))
