// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
import { anyType, at, call, context, decl, eq, field, fmt, gt, hidden, If, len, listFor, listType, local, not, oneOf, onlyIf, or, paramRefs, spread, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { strconv } from "../../ts/stdlib";
import { builtin, query } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const portStr = hidden("portStr");
const collect = query.CollectServiceEndpoints.result("collect");
const endpoint = local("endpoint");
const eps = local("eps");
const eps_port_filtered = local("eps_port_filtered");
const eps_port_name_filtered = local("eps_port_name_filtered");
const outputs = local("outputs");
const tmps = local("tmps");

console.log(defineWorkflowStep({
	name: "collect-service-endpoints",
	imports: ["vela/builtin", "vela/query"],
	description: "Collect service endpoints for the application.",
	params: decl({
		"name": t.string().describe("Specify the name of the application").default(ctx.name),
		"namespace": t.string().describe("Specify the namespace of the application").default(ctx.namespace),
		"components": t.list(t.string()).describe("Filter the component of the endpoints").optional(),
		"port": t.int().describe("Filter the port of the endpoints").optional(),
		"portName": t.string().describe("Filter the port name of the endpoints").optional(),
		"outer": t.bool().describe("Filter the endpoint that are only outer").optional(),
		"protocal": t.enum("http", "https").describe("The protocal of endpoint url").default("http"),
	}),
	category: "Application Delivery",
	idempotent: true,
	run: {
		collect: query.CollectServiceEndpoints.callWith({
			app: {
				name: p.name,
				namespace: p.namespace,
				filter: {
					[If(p.components.isSet())]: {
						components: p.components,
					},
				},
			},
		}),
		outputs: {
			eps_port_name_filtered: oneOf(listType(anyType)).default([]),
			[If(p.portName.isUnset())]: {
				eps_port_name_filtered: collect.returns().list,
			},
			[If(p.portName.isSet())]: {
				eps_port_name_filtered: listFor(collect.returns().list, (item) => onlyIf(eq(p.portName, item.endpoint.portName), item)),
			},
			eps_port_filtered: oneOf(listType(anyType)).default([]),
			[If(p.port.isUnset())]: {
				eps_port_filtered: eps_port_name_filtered,
			},
			[If(p.port.isSet())]: {
				eps_port_filtered: listFor(eps_port_name_filtered, (epsPortNameFiltered) => onlyIf(eq(p.port, epsPortNameFiltered.endpoint.port), epsPortNameFiltered)),
			},
			eps: eps_port_filtered,
			endpoints: oneOf(listType(anyType)).default([]),
			[If(p.outer.isSet())]: {
				tmps: listFor(eps, (ep) => ({
						...spread(ep),
						[If(ep.endpoint.inner.isUnset())]: {
							outer: true,
						},
						[If(ep.endpoint.inner.isSet())]: {
							outer: not(ep.endpoint.inner),
						},
					})),
				endpoints: listFor(tmps, (tmp) => onlyIf(or(not(p.outer), tmp.outer), tmp)),
			},
			[If(p.outer.isUnset())]: {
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
