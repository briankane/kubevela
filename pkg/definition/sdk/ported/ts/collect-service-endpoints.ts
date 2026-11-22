// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
import { all, and, anyType, at, call, Clause, clauses, context, cue, decl, Doc, each, embed, eq, field, fmt, For, gt, hidden, If, len, Let, listType, local, ne, not, oneOf, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { strconv } from "../../ts/stdlib";
import { builtin, query } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const portStr = hidden("portStr");
const collect = local("collect");
const endpoint = local("endpoint");
const ep = local("ep");
const eps = local("eps");
const eps_port_filtered = local("eps_port_filtered");
const eps_port_name_filtered = local("eps_port_name_filtered");
const outputs = local("outputs");
const tmps = local("tmps");

console.log(defineWorkflowStep({
	name: "collect-service-endpoints",
	imports: ["vela/builtin", "vela/query"],
	description: "Collect service endpoints for the application.",
	category: "Application Delivery",
	params: decl({
		"name": t.string().describe("Specify the name of the application").default(ctx.name),
		"namespace": t.string().describe("Specify the namespace of the application").default(ctx.namespace),
		"components": t.list(t.string()).describe("Filter the component of the endpoints").optional(),
		"port": t.int().describe("Filter the port of the endpoints").optional(),
		"portName": t.string().describe("Filter the port name of the endpoints").optional(),
		"outer": t.bool().describe("Filter the endpoint that are only outer").optional(),
		"protocal": t.enum("http", "https").describe("The protocal of endpoint url").default("http"),
	}),
	run: {
		collect: all(query.CollectServiceEndpoints, {
			$params: {
				app: {
					name: p.name,
					namespace: p.namespace,
					filter: {
						[If(p.components.isSet())]: {
							components: p.components,
						},
					},
				},
			},
		}),
		outputs: {
			eps_port_name_filtered: oneOf(listType(anyType)).default([]),
			[If(not(p.portName.isSet()))]: {
				eps_port_name_filtered: collect.$returns.list,
			},
			[If(p.portName.isSet())]: {
				eps_port_name_filtered: [
					each(clauses(For("ep", collect.$returns.list), If(eq(p.portName, ep.endpoint.portName))), ep),
				],
			},
			eps_port_filtered: oneOf(listType(anyType)).default([]),
			[If(not(p.port.isSet()))]: {
				eps_port_filtered: eps_port_name_filtered,
			},
			[If(p.port.isSet())]: {
				eps_port_filtered: [
					each(clauses(For("ep", eps_port_name_filtered), If(eq(p.port, ep.endpoint.port))), ep),
				],
			},
			eps: eps_port_filtered,
			endpoints: oneOf(listType(anyType)).default([]),
			[If(p.outer.isSet())]: {
				tmps: [
					each(For("ep", eps), {
						[embed()]: ep,
						[If(not(ep.endpoint.inner.isSet()))]: {
							outer: true,
						},
						[If(ep.endpoint.inner.isSet())]: {
							outer: not(ep.endpoint.inner),
						},
					}),
				],
				endpoints: [
					each(clauses(For("ep", tmps), If(or(not(p.outer), ep.outer))), ep),
				],
			},
			[If(not(p.outer.isSet()))]: {
				endpoints: eps_port_filtered,
			},
		},
		wait: call(builtin.ConditionalWait, {
			continue: gt(len(outputs.endpoints), 0),
		}),
		value: {
			[If(gt(len(outputs.endpoints), 0))]: {
				endpoint: field(at(outputs.endpoints, 0), "endpoint"),
				[portStr]: strconv.formatInt(endpoint.port, 10),
				url: fmt`${p.protocal}://${endpoint.host}:${portStr}`,
			},
		},
	},
}));
