// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "collect-service-endpoints",
	imports: ["strconv", "vela/builtin", "vela/query"],
	spec: {
		description: "Collect service endpoints for the application.",
		category: "Application Delivery",
		params: decl({
			"name": t.string().describe("Specify the name of the application").default(cue("context.name")),
			"namespace": t.string().describe("Specify the namespace of the application").default(cue("context.namespace")),
			"components": t.list(t.string()).describe("Filter the component of the endpoints").optional(),
			"port": t.int().describe("Filter the port of the endpoints").optional(),
			"portName": t.string().describe("Filter the port name of the endpoints").optional(),
			"outer": t.bool().describe("Filter the endpoint that are only outer").optional(),
			"protocal": t.enum("http", "https").describe("The protocal of endpoint url").default("http"),
		}),
		run: {
			collect: cue(String.raw`query.#CollectServiceEndpoints & {
	$params: app: {
		name:      params.name.value
		namespace: params.namespace.value
		filter: {
			if params.components.value != _|_ {
				components: params.components.value
			}
		}
	}
}`),
			outputs: cue(String.raw`{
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
}`),
			wait: cue(String.raw`builtin.#ConditionalWait & {
	$params: continue: len(outputs.endpoints) > 0
}`),
			value: cue(String.raw`{
	if len(outputs.endpoints) > 0 {
		endpoint: outputs.endpoints[0].endpoint
		_portStr: strconv.FormatInt(endpoint.port, 10)
		url:      "\(params.protocal.value)://\(endpoint.host):\(_portStr)"
	}
}`),
		},
	},
}));
