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
							ports: listFor(p.port, (port2) => ({
									name: add("port-", strconv.formatInt(port2, 10)),
									port: port2,
									targetPort: port2,
								})),
						},
					},
					[If(p.ports.isSet())]: {
						ports: listFor(p.ports, (port2) => ({
								port: port2.port,
								targetPort: port2.port,
								[If(port2.name.isSet())]: {
									name: port2.name,
								},
								[If(port2.name.isUnset())]: {
									[name]: add("port-", strconv.formatInt(port2.port, 10)),
									name: stringType.default(name),
									[If(ne(port2.protocol, "TCP"))]: {
										name: add(add(name, "-"), strings.toLower(port2.protocol)),
									},
								},
								[If(port2.nodePort.isSet())]: {
									[If(eq(p.type, "NodePort"))]: {
										nodePort: port2.nodePort,
									},
								},
								[If(port2.protocol.isSet())]: {
									protocol: port2.protocol,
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
	],
}));
