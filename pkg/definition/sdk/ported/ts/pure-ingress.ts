// pure-ingress, generated from its CUE by structured.GenerateSDK.
import { add, at, context, decl, def, field, firstOf, gt, If, intType, len, Let, listForKV, local, lt, mapType, not, onlyIf, parameterSchema, paramRefs, stringType } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const backend = def("Backend");
const domain = def("Domain");
const http = def("HTTP");
const ingressAPIVersion = def("IngressAPIVersion");
const legacy = def("Legacy");
const port = def("port");
const service = def("service");
const host = local("host");
const lb = local("lb");
const rules = local("rules");

console.log(defineTrait({
	name: "pure-ingress",
	helpers: {
		// Clusters before 1.19 serve only the beta Ingress API.
		[legacy]: lt(ctx.clusterVersion.minor, 19),
		[ingressAPIVersion]: firstOf(onlyIf(legacy, "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		[backend]: {
			[service]: stringType,
			[port]: intType,
			[If(legacy)]: {
				serviceName: service,
				servicePort: port,
			},
			[If(not(legacy))]: {
				service: {
					name: service,
					port: {
						number: port,
					},
				},
			},
		},
		[domain]: parameterSchema.with({
			type: stringType,
			description: "Specify the domain you want to expose",
		}),
		[http]: parameterSchema.with({
			type: mapType(intType),
			required: true,
			description: "Specify the mapping relationship between the http path and the workload port",
		}),
	},
	description: "Enable public web traffic for the component without creating a Service.",
	labels: {
		"ui-hidden": "true",
		"definition.oam.dev/deprecated": "true",
		"definition.oam.dev/permit-deprecated-usage": "true",
	},
	params: decl({
		"domain": domain.with({
			required: true,
		}),
		"http": http,
	}),
	outputs: {
		ingress: {
			resource: {
				apiVersion: ingressAPIVersion,
				kind: "Ingress",
				metadata: {
					name: ctx.name,
				},
				spec: {
					rules: [
						{
							host: p.domain,
							http: {
								paths: listForKV(p.http, (key_, http2) => ({
										path: key_,
										[If(not(legacy))]: {
											pathType: "ImplementationSpecific",
										},
										backend: backend.with({
											[service]: ctx.name,
											[port]: http2,
										}),
									})),
							},
						},
					],
				},
			},
		},
	},
	status: {
		[Let("lb")]: ctx.outputs.ingress.status.loadBalancer,
		[Let("rules")]: ctx.outputs.ingress.spec.rules,
		[Let("host")]: firstOf(onlyIf(rules.isSet(), onlyIf(gt(len(rules), 0), onlyIf(field(at(rules, 0), "host").isSet(), field(at(rules, 0), "host")))), ""),
		message: firstOf(onlyIf(lb.ingress.isUnset(), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), " --route'\n")), onlyIf(lb.ingress.isSet(), onlyIf(gt(len(lb.ingress), 0), onlyIf(field(at(lb.ingress, 0), "ip").isSet(), add(add(add("Visiting URL: ", host), ", IP: "), field(at(lb.ingress, 0), "ip"))))), onlyIf(lb.ingress.isSet(), onlyIf(gt(len(lb.ingress), 0), add("Visiting URL: ", host)))),
	},
	podDisruptive: false,
	appliesTo: [
		"*",
	],
	conflictsWith: [],
	workloadRefPath: "",
}));
