// expose, generated from its CUE by structured.GenerateSDK.
import { add, and, at, context, decl, eq, field, firstOf, fmt, hidden, If, intType, labelAppComponent, Let, listFor, listType, local, mapType, marked, ne, oneOf, onlyIf, optional, or, orElse, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { service } from "../../ts/kinds";
import { strconv, strings } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const name = hidden("name");
const ip = local("ip");
const svc = local("svc");

console.log(defineTrait({
	name: "expose",
	description: "Expose port to enable web traffic for your component.",
	params: decl({
		"port": t.list(t.int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
		"ports": paramOf(listType({
	port: marked(intType).usage("Number of port to expose on the pod's IP address"),
	[optional("name")]: marked(stringType).usage("Name of the port"),
	protocol: marked(oneOf("UDP", "SCTP").default("TCP")).usage("Protocol for port. Must be UDP, TCP, or SCTP"),
	[optional("nodePort")]: marked(intType).usage("exposed node port. Only Valid when exposeType is NodePort"),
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
					[If(p.matchLabels.isUnset())]: {
						selector: {
							[labelAppComponent]: ctx.name,
						},
					},
					[If(p.matchLabels.isSet())]: {
						selector: p.matchLabels,
					},
					[If(p.port.isSet())]: {
						[If(p.ports.isUnset())]: {
							ports: listFor(p.port, (port) => ({
									name: add("port-", strconv.formatInt(port, 10)),
									port: port,
									targetPort: port,
								})),
						},
					},
					[If(p.ports.isSet())]: {
						ports: listFor(p.ports, (port) => ({
								port: port.port,
								targetPort: port.port,
								[If(port.name.isSet())]: {
									name: port.name,
								},
								[If(port.name.isUnset())]: {
									[name]: add("port-", strconv.formatInt(port.port, 10)),
									name: stringType.default(name),
									[If(ne(port.protocol, "TCP"))]: {
										name: add(add(name, "-"), strings.toLower(port.protocol)),
									},
								},
								[If(port.nodePort.isSet())]: {
									[If(eq(p.type, "NodePort"))]: {
										nodePort: port.nodePort,
									},
								},
								[If(port.protocol.isSet())]: {
									protocol: port.protocol,
								},
							})),
					},
					type: p.type,
				},
			}),
		},
	},
	status: {
		[Let("svc")]: ctx.outputs.service,
		[Let("ip")]: orElse(field(at(svc.status.loadBalancer.ingress, 0), "ip"), ""),
		healthy: or(ne(svc.spec.type, "LoadBalancer"), ne(ip, "")),
		message: firstOf(onlyIf(eq(svc.spec.type, "ClusterIP"), fmt`ClusterIP: ${svc.spec.clusterIP}`), onlyIf(and(eq(svc.spec.type, "LoadBalancer"), ne(ip, "")), fmt`ExternalIP: ${ip}`), onlyIf(eq(svc.spec.type, "LoadBalancer"), "ExternalIP: Pending"), ""),
	},
	podDisruptive: false,
	stage: "PostDispatch",
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	],
}));
