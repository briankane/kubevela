// expose, generated from its CUE by structured.GenerateSDK.
import { add, all, and, call, Clause, context, cue, decl, Doc, each, eq, firstOf, fmt, For, hidden, If, intType, labelAppComponent, Let, listType, local, mapType, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { service } from "../../ts/kinds";
import { strconv, strings } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const name = hidden("name");
const ip = local("ip");
const p_ = local("p");
const svc = local("svc");
const v = local("v");

console.log(defineTrait({
	name: "expose",
	description: "Expose port to enable web traffic for your component.",
	podDisruptive: false,
	stage: "PostDispatch",
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
	],
	params: decl({
		"port": t.list(t.int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
		"ports": paramOf(listType({
	[Doc("port")]: usage("Number of port to expose on the pod's IP address"),
	port: intType,
	[Doc(optional("name"))]: usage("Name of the port"),
	[optional("name")]: stringType,
	[Doc("protocol")]: usage("Protocol for port. Must be UDP, TCP, or SCTP"),
	protocol: oneOf("UDP", "SCTP").default("TCP"),
	[Doc(optional("nodePort"))]: usage("exposed node port. Only Valid when exposeType is NodePort"),
	[optional("nodePort")]: intType,
})).describe("Specify portsyou want customer traffic sent to").optional(),
		"annotations": paramOf(mapType(stringType)).describe("Specify the annotations of the exposed service"),
		"matchLabels": paramOf(mapType(stringType)).optional(),
		"type": t.enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
	}),
	outputs: {
		service: {
			resource: service({
				metadata: {
					name: ctx.name,
					annotations: p.annotations,
				},
				spec: {
					[If(not(p.matchLabels.isSet()))]: {
						selector: {
							[labelAppComponent]: ctx.name,
						},
					},
					[If(p.matchLabels.isSet())]: {
						selector: p.matchLabels,
					},
					[Clause("if params.port.value != _|_ if params.ports.value == _|_")]: {
						ports: [
							each(For("p", p.port), {
								name: add("port-", strconv.formatInt(p_, 10)),
								port: p_,
								targetPort: p_,
							}),
						],
					},
					[If(p.ports.isSet())]: {
						ports: [
							each(For("v", p.ports), {
								port: v.port,
								targetPort: v.port,
								[If(v.name.isSet())]: {
									name: v.name,
								},
								[If(not(v.name.isSet()))]: {
									[name]: add("port-", strconv.formatInt(v.port, 10)),
									name: stringType.default(name),
									[If(ne(v.protocol, "TCP"))]: {
										name: add(add(name, "-"), strings.toLower(v.protocol)),
									},
								},
								[Clause("if v.nodePort != _|_ if params.type.value == \"NodePort\"")]: {
									nodePort: v.nodePort,
								},
								[If(v.protocol.isSet())]: {
									protocol: v.protocol,
								},
							}),
						],
					},
					type: p.type,
				},
			}),
		},
	},
	status: {
		[Let("svc")]: ctx.outputs.service,
		[Let("ip")]: firstOf(each(If(cue("svc.status.loadBalancer.ingress[0].ip").isSet()), cue("svc.status.loadBalancer.ingress[0].ip")), ""),
		healthy: or(ne(svc.spec.type, "LoadBalancer"), ne(ip, "")),
		message: firstOf(each(If(eq(svc.spec.type, "ClusterIP")), fmt`ClusterIP: ${svc.spec.clusterIP}`), each(If(and(eq(svc.spec.type, "LoadBalancer"), ne(ip, ""))), fmt`ExternalIP: ${ip}`), each(If(eq(svc.spec.type, "LoadBalancer")), "ExternalIP: Pending"), ""),
	},
}));
