"""collect-service-endpoints, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"collect-service-endpoints",
	{
		"description": "Collect service endpoints for the application.",
		"category": "Application Delivery",
		"params": decl({
			"name": string().describe("Specify the name of the application").default(cue("context.name")),
			"namespace": string().describe("Specify the namespace of the application").default(cue("context.namespace")),
			"components": list_of(string()).describe("Filter the component of the endpoints").optional(),
			"port": integer().describe("Filter the port of the endpoints").optional(),
			"portName": string().describe("Filter the port name of the endpoints").optional(),
			"outer": boolean().describe("Filter the endpoint that are only outer").optional(),
			"protocal": enum("http", "https").describe("The protocal of endpoint url").default("http"),
		}),
		"run": {
			"collect": cue(r'''query.#CollectServiceEndpoints & {
	$params: app: {
		name:      params.name.value
		namespace: params.namespace.value
		filter: {
			if params.components.value != _|_ {
				components: params.components.value
			}
		}
	}
}'''),
			"outputs": cue(r'''{
	eps_port_name_filtered: *[] | [...]
	if params.portName.value == _|_ {
		eps_port_name_filtered: collect.$returns.list
	}
	if params.portName.value != _|_ {
		eps_port_name_filtered: [for ep in collect.$returns.list if params.portName.value == ep.endpoint.portName {ep}]
	}

	eps_port_filtered: *[] | [...]
	if params.port.value == _|_ {
		eps_port_filtered: eps_port_name_filtered
	}
	if params.port.value != _|_ {
		eps_port_filtered: [for ep in eps_port_name_filtered if params.port.value == ep.endpoint.port {ep}]
	}
	eps: eps_port_filtered
	endpoints: *[] | [...]
	if params.outer.value != _|_ {
		tmps: [for ep in eps {
			ep
			if ep.endpoint.inner == _|_ {
				outer: true
			}
			if ep.endpoint.inner != _|_ {
				outer: !ep.endpoint.inner
			}
		}]
		endpoints: [for ep in tmps if (!params.outer.value || ep.outer) {ep}]
	}
	if params.outer.value == _|_ {
		endpoints: eps_port_filtered
	}
}'''),
			"wait": cue(r'''builtin.#ConditionalWait & {
	$params: continue: len(outputs.endpoints) > 0
}'''),
			"value": cue(r'''{
	if len(outputs.endpoints) > 0 {
		endpoint: outputs.endpoints[0].endpoint
		_portStr: strconv.FormatInt(endpoint.port, 10)
		url:      "\(params.protocal.value)://\(endpoint.host):\(_portStr)"
	}
}'''),
		},
	},
	imports=["strconv", "vela/builtin", "vela/query"],
))
