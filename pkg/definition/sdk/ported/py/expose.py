"""expose, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"expose",
	{
		"description": "Expose port to enable web traffic for your component.",
		"podDisruptive": False,
		"stage": "PostDispatch",
		"appliesTo": [
			"deployments.apps",
			"statefulsets.apps",
		],
		"params": decl({
			"port": list_of(integer()).describe("Deprecated, the old way to specify the exposion ports").optional(),
			"ports": cue_type(r'''[...{
	// +usage=Number of port to expose on the pod's IP address
	port: int
	// +usage=Name of the port
	name?: string
	// +usage=Protocol for port. Must be UDP, TCP, or SCTP
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=exposed node port. Only Valid when exposeType is NodePort
	nodePort?: int
}]''').describe("Specify portsyou want customer traffic sent to").optional(),
			"annotations": cue_type(r'''{
	[string]: string
}''').describe("Specify the annotations of the exposed service"),
			"matchLabels": cue_type(r'''{
	[string]: string
}''').optional(),
			"type": enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
		}),
		"outputs": {
			"service": {
				"resource": {
					"apiVersion": "v1",
					"kind": "Service",
					"metadata": {
						"name": ctx.name,
						"annotations": p.annotations,
					},
					"spec": cue(r'''{
	if params.matchLabels.value == _|_ {
		selector: "app.oam.dev/component": context.name
	}
	if params.matchLabels.value != _|_ {
		selector: params.matchLabels.value
	}

	// compatible with the old way
	if params.port.value != _|_ if params.ports.value == _|_ {
		ports: [for p in params.port.value {
			name:       "port-" + strconv.FormatInt(p, 10)
			port:       p
			targetPort: p
		}]
	}
	if params.ports.value != _|_ {
		ports: [for v in params.ports.value {
			port:       v.port
			targetPort: v.port
			if v.name != _|_ {
				name: v.name
			}
			if v.name == _|_ {
				_name: "port-" + strconv.FormatInt(v.port, 10)
				name:  *_name | string
				if v.protocol != "TCP" {
					name: _name + "-" + strings.ToLower(v.protocol)
				}
			}
			if v.nodePort != _|_ if params.type.value == "NodePort" {
				nodePort: v.nodePort
			}
			if v.protocol != _|_ {
				protocol: v.protocol
			}
		}]
	}
	type: params.type.value
}'''),
				},
			},
		},
		"status": {
			Let("svc"): ctx.outputs.service,
			Let("ip"): cue("[if svc.status.loadBalancer.ingress[0].ip != _|_ {svc.status.loadBalancer.ingress[0].ip}, \"\"][0]"),
			"healthy": or_(ne(cue("svc.spec.type"), "LoadBalancer"), ne(cue("ip"), "")),
			"message": cue(r'''[
	if svc.spec.type == "ClusterIP" {"ClusterIP: \(svc.spec.clusterIP)"},
	if svc.spec.type == "LoadBalancer" && ip != "" {"ExternalIP: \(ip)"},
	if svc.spec.type == "LoadBalancer" {"ExternalIP: Pending"},
	"",
][0]'''),
		},
	},
	imports=["strconv", "strings"],
))
