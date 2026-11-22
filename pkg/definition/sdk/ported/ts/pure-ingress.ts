// pure-ingress, generated from its CUE by structured.GenerateSDK.
import { add, all, at, context, decl, def, field, firstOf, gt, If, intType, len, Let, listForKV, local, lt, mapType, not, onlyIf, parameterSchema, paramRefs, stringType } from "../../ts/typed";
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
		[domain]: all(parameterSchema, {
			type: stringType,
			description: "Specify the domain you want to expose",
		}),
		[http]: all(parameterSchema, {
			type: mapType(intType),
			required: true,
			description: "Specify the mapping relationship between the http path and the workload port",
		}),
	},
	description: "Enable public web traffic for the component without creating a Service.",
	labels: {
		"ui-hidden": "true",
		deprecated: "true",
	},
	podDisruptive: false,
	appliesTo: [
		"*",
	],
	conflictsWith: [],
	workloadRefPath: "",
	params: decl({
		"domain": all(domain, {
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
								paths: [
									listForKV(p.http, (k, v) => ({
											path: k,
											[If(not(legacy))]: {
												pathType: "ImplementationSpecific",
											},
											backend: all(backend, {
												[service]: ctx.name,
												[port]: v,
											}),
										})),
								],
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
		message: firstOf(onlyIf(not(lb.ingress.isSet()), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), " --route'\n")), onlyIf(lb.ingress.isSet(), onlyIf(gt(len(lb.ingress), 0), onlyIf(field(at(lb.ingress, 0), "ip").isSet(), add(add(add("Visiting URL: ", host), ", IP: "), field(at(lb.ingress, 0), "ip"))))), onlyIf(lb.ingress.isSet(), onlyIf(gt(len(lb.ingress), 0), add("Visiting URL: ", host)))),
	},
}));
