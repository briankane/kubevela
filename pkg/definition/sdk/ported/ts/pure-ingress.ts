// pure-ingress, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, Let, local, ne, not, or, parameterSchema, paramRefs, rawParam, stringType, t } from "../../ts/typed";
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
const k = local("k");
const v = local("v");

console.log(defineTrait({
	name: "pure-ingress",
	helpers: {
		// Clusters before 1.19 serve only the beta Ingress API.
		[legacy]: cue("context.clusterVersion.minor \u003c 19"),
		[ingressAPIVersion]: cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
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
			type: cue(String.raw`{
	[string]: int
}`),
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
		"domain": rawParam("#Domain \u0026 {required: true}"),
		"http": rawParam("#HTTP"),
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
		[Let("host")]: cue("[if rules != _|_ if len(rules) \u003e 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
		message: cue(String.raw`[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]`),
	},
}));
