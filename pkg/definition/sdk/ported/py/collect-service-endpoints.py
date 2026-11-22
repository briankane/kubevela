"""collect-service-endpoints, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, any_type, at, call, clauses,
                                     context, cue, decl, each, embed, eq, field, gt, hidden, len_, list_type, local, ne,
                                     not_, one_of, or_, param_refs, raw_param)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import strconv
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, QueryCollectServiceEndpoints

p = param_refs()
ctx = context()
portStr = hidden("portStr")
collect = local("collect")
endpoint = local("endpoint")
ep = local("ep")
eps = local("eps")
eps_port_filtered = local("eps_port_filtered")
eps_port_name_filtered = local("eps_port_name_filtered")
outputs = local("outputs")
tmps = local("tmps")

print(define_workflow_step(
	"collect-service-endpoints",
	imports=["vela/builtin", "vela/query"],
	description="Collect service endpoints for the application.",
	category="Application Delivery",
	params=decl({
		"name": string().describe("Specify the name of the application").default(ctx.name),
		"namespace": string().describe("Specify the namespace of the application").default(ctx.namespace),
		"components": list_of(string()).describe("Filter the component of the endpoints").optional(),
		"port": integer().describe("Filter the port of the endpoints").optional(),
		"portName": string().describe("Filter the port name of the endpoints").optional(),
		"outer": boolean().describe("Filter the endpoint that are only outer").optional(),
		"protocal": enum("http", "https").describe("The protocal of endpoint url").default("http"),
	}),
	run={
		"collect": all_of(QueryCollectServiceEndpoints, {
			"$params": {
				"app": {
					"name": p.name,
					"namespace": p.namespace,
					"filter": {
						If(p.components.is_set()): {
							"components": p.components,
						},
					},
				},
			},
		}),
		"outputs": {
			"eps_port_name_filtered": one_of(list_type(any_type)).default([]),
			If(not_(p.portName.is_set())): {
				"eps_port_name_filtered": collect["$returns"].list,
			},
			If(p.portName.is_set()): {
				"eps_port_name_filtered": [
					each(clauses(For("ep", collect["$returns"].list), If(eq(p.portName, ep.endpoint.portName))), ep),
				],
			},
			"eps_port_filtered": one_of(list_type(any_type)).default([]),
			If(not_(p.port.is_set())): {
				"eps_port_filtered": eps_port_name_filtered,
			},
			If(p.port.is_set()): {
				"eps_port_filtered": [
					each(clauses(For("ep", eps_port_name_filtered), If(eq(p.port, ep.endpoint.port))), ep),
				],
			},
			"eps": eps_port_filtered,
			"endpoints": one_of(list_type(any_type)).default([]),
			If(p.outer.is_set()): {
				"tmps": [
					each(For("ep", eps), {
						embed(): ep,
						If(not_(ep.endpoint.inner.is_set())): {
							"outer": True,
						},
						If(ep.endpoint.inner.is_set()): {
							"outer": not_(ep.endpoint.inner),
						},
					}),
				],
				"endpoints": [
					each(clauses(For("ep", tmps), If(or_(not_(p.outer), ep.outer))), ep),
				],
			},
			If(not_(p.outer.is_set())): {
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
