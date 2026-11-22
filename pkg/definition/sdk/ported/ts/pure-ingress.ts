// pure-ingress, generated from its CUE by structured.GenerateSDK.
import { add, all, and, at, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, field, firstOf, For, gt, If, intType, len, Let, local, lt, mapType, ne, not, or, parameterSchema, paramRefs, rawParam, stringType, t } from "../../ts/typed";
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
const k = local("k");
const lb = local("lb");
const rules = local("rules");
const v = local("v");

console.log(defineTrait({
	name: "pure-ingress",
	helpers: {
		// Clusters before 1.19 serve only the beta Ingress API.
		[legacy]: lt(ctx.clusterVersion.minor, 19),
		[ingressAPIVersion]: firstOf(each(If(legacy), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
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
									each(For("k, v", p.http), {
										path: k,
										[If(not(legacy))]: {
											pathType: "ImplementationSpecific",
										},
										backend: all(backend, {
											[service]: ctx.name,
											[port]: v,
										}),
									}),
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
		[Let("host")]: firstOf(each(clauses(If(rules.isSet()), If(gt(len(rules), 0)), If(field(at(rules, 0), "host").isSet())), field(at(rules, 0), "host")), ""),
		message: firstOf(each(If(not(lb.ingress.isSet())), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), " --route'\n")), each(clauses(If(lb.ingress.isSet()), If(gt(len(lb.ingress), 0)), If(field(at(lb.ingress, 0), "ip").isSet())), add(add(add("Visiting URL: ", host), ", IP: "), field(at(lb.ingress, 0), "ip"))), each(clauses(If(lb.ingress.isSet()), If(gt(len(lb.ingress), 0))), add("Visiting URL: ", host))),
	},
}));
