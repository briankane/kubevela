"""collect-service-endpoints, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, enum, fmt, integer, list_of, string
from vela_definitions.define import (If, any_type, at, call, context, decl, eq, field, gt, hidden, len_, list_for,
                                     list_type, local, not_, one_of, only_if, or_, param_refs, spread)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import strconv
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, QueryCollectServiceEndpoints

p = param_refs()
ctx = context()
portStr = hidden("portStr")
collect = QueryCollectServiceEndpoints.result("collect")
endpoint = local("endpoint")
eps = local("eps")
eps_port_filtered = local("eps_port_filtered")
eps_port_name_filtered = local("eps_port_name_filtered")
outputs = local("outputs")
tmps = local("tmps")

print(define_workflow_step(
	"collect-service-endpoints",
	imports=["vela/builtin", "vela/query"],
	description="Collect service endpoints for the application.",
	params=decl({
		"name": string().describe("Specify the name of the application").default(ctx.name),
		"namespace": string().describe("Specify the namespace of the application").default(ctx.namespace),
		"components": list_of(string()).describe("Filter the component of the endpoints").optional(),
		"port": integer().describe("Filter the port of the endpoints").optional(),
		"portName": string().describe("Filter the port name of the endpoints").optional(),
		"outer": boolean().describe("Filter the endpoint that are only outer").optional(),
		"protocal": enum("http", "https").describe("The protocal of endpoint url").default("http"),
	}),
	category="Application Delivery",
	idempotent=True,
	run={
		"collect": QueryCollectServiceEndpoints.call_with({
			"app": {
				"name": p.name,
				"namespace": p.namespace,
				"filter": {
					If(p.components.is_set()): {
						"components": p.components,
					},
				},
			},
		}),
		"outputs": {
			"eps_port_name_filtered": one_of(list_type(any_type)).default([]),
			If(p.portName.is_unset()): {
				"eps_port_name_filtered": collect.returns().list,
			},
			If(p.portName.is_set()): {
				"eps_port_name_filtered": list_for(collect.returns().list, lambda item: only_if(eq(p.portName, item.endpoint.portName), item)),
			},
			"eps_port_filtered": one_of(list_type(any_type)).default([]),
			If(p.port.is_unset()): {
				"eps_port_filtered": eps_port_name_filtered,
			},
			If(p.port.is_set()): {
				"eps_port_filtered": list_for(eps_port_name_filtered, lambda epsPortNameFiltered: only_if(eq(p.port, epsPortNameFiltered.endpoint.port), epsPortNameFiltered)),
			},
			"eps": eps_port_filtered,
			"endpoints": one_of(list_type(any_type)).default([]),
			If(p.outer.is_set()): {
				"tmps": list_for(eps, lambda ep: {
						**spread(ep),
						If(ep.endpoint.inner.is_unset()): {
							"outer": True,
						},
						If(ep.endpoint.inner.is_set()): {
							"outer": not_(ep.endpoint.inner),
						},
					}),
				"endpoints": list_for(tmps, lambda tmp: only_if(or_(not_(p.outer), tmp.outer), tmp)),
			},
			If(p.outer.is_unset()): {
				"endpoints": eps_port_filtered,
			},
		},
		"wait": call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
			continue_=gt(len_(outputs.endpoints), 0),
		)),
		"value": {
			If(gt(len_(outputs.endpoints), 0)): {
				"endpoint": field(at(outputs.endpoints, 0), "endpoint"),
				portStr: strconv.format_int(endpoint.port, 10),
				"url": fmt("{}://{}:{}", p.protocal, endpoint.host, portStr),
			},
		},
	},
))
