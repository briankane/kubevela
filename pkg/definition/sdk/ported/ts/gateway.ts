// gateway, generated from its CUE by structured.GenerateSDK.
import { add, all, and, at, call, Clause, clauses, context, cue, decl, def, Doc, each, eq, field, firstOf, fmt, For, gt, If, intType, key, labelAppComponent, len, Let, local, lt, mapType, ne, not, oneOf, or, parameterSchema, paramOf, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";
import { service } from "../../ts/kinds";
import { strconv } from "../../ts/stdlib";

const p = paramRefs();
const ctx = context();
const backend = def("Backend");
const domain = def("Domain");
const http = def("HTTP");
const ingressAPIVersion = def("IngressAPIVersion");
const legacy = def("Legacy");
const port = def("port");
const service_ = def("service");
const hosts = local("hosts");
const i = local("i");
const ig = local("ig");
const ingressName = local("ingressName");
const ingresses = local("ingresses");
const k = local("k");
const lb = local("lb");
const lbs = local("lbs");
const r = local("r");
const serviceName = local("serviceName");
const suffix = local("suffix");
const v = local("v");

console.log(defineTrait({
	name: "gateway",
	helpers: {
		// Clusters before 1.19 serve only the beta Ingress API.
		[legacy]: lt(ctx.clusterVersion.minor, 19),
		[ingressAPIVersion]: firstOf(each(If(legacy), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		[backend]: {
			[service_]: stringType,
			[port]: intType,
			[If(legacy)]: {
				serviceName: service_,
				servicePort: port,
			},
			[If(not(legacy))]: {
				service: {
					name: service_,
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
	more: {
		// a name suffixes every object, so several gateways can sit on one component
		[Let("suffix")]: firstOf(each(If(p.name.isSet()), add("-", p.name)), ""),
		[Let("serviceName")]: oneOf(add(ctx.name, suffix)).default(p.existingServiceName),
		[Let("ingressName")]: add(ctx.name, suffix),
	},
	description: "Enable public web traffic for the component, the ingress API matches K8s v1.20+.",
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
	],
	params: decl({
		"domain": domain,
		"http": http,
		"class": t.string().describe("Specify the class of ingress to use").default("nginx"),
		"classInSpec": t.bool().describe("Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation.").default(false),
		"secretName": t.string().describe("Specify the secret name you want to quote to use tls.").optional(),
		"gatewayHost": t.string().describe("Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty.").optional(),
		"name": t.string().describe("Specify a unique name for this gateway, required to support multiple gateway traits on a component").optional(),
		"pathType": t.enum("ImplementationSpecific", "Prefix", "Exact").describe("Specify a pathType for the ingress rules, defaults to \"ImplementationSpecific\"").default("ImplementationSpecific"),
		"annotations": paramOf(mapType(stringType)).describe("Specify the annotations to be added to the ingress").optional(),
		"labels": paramOf(mapType(stringType)).describe("Specify the labels to be added to the ingress").optional(),
		"existingServiceName": t.string().describe("If specified, use an existing Service rather than creating one").optional(),
	}),
	outputs: {
		[key(add("service", suffix))]: {
			when: not(p.existingServiceName.isSet()),
			resource: service({
				metadata: {
					name: serviceName,
				},
				spec: {
					selector: {
						[labelAppComponent]: ctx.name,
					},
					ports: [
						each(For("_, v", p.http), {
							name: add("port-", strconv.formatInt(v, 10)),
							port: v,
							targetPort: v,
						}),
					],
				},
			}),
		},
		[key(add("ingress", suffix))]: {
			resource: {
				apiVersion: ingressAPIVersion,
				kind: "Ingress",
				metadata: {
					name: ingressName,
					annotations: {
						[If(not(p.classInSpec))]: {
							"kubernetes.io/ingress.class": p.class,
						},
						[If(p.gatewayHost.isSet())]: {
							"ingress.controller/host": p.gatewayHost,
						},
						[clauses(If(p.annotations.isSet()), For("k, v", p.annotations))]: {
							[key(fmt`${k}`)]: fmt`${v}`,
						},
					},
					labels: {
						[clauses(If(p.labels.isSet()), For("k, v", p.labels))]: {
							[key(fmt`${k}`)]: fmt`${v}`,
						},
					},
				},
				spec: {
					[If(p.classInSpec)]: {
						ingressClassName: p.class,
					},
					[If(p.secretName.isSet())]: {
						tls: [
							{
								hosts: [
									p.domain,
								],
								secretName: p.secretName,
							},
						],
					},
					rules: [
						{
							[If(p.domain.isSet())]: {
								host: p.domain,
							},
							http: {
								paths: [
									each(For("k, v", p.http), {
										path: k,
										pathType: p.pathType,
										backend: all(backend, {
											[service_]: serviceName,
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
		[Let("ingresses")]: [
			each(clauses(For("i", ctx.outputs), If(eq(i.kind, "Ingress")), If(eq(i.metadata.name, ingressName))), i),
		],
		[Let("lbs")]: [
			each(clauses(For("ig", ingresses), If(ig.status.loadBalancer.ingress.isSet()), For("lb", ig.status.loadBalancer.ingress)), lb),
		],
		[Let("hosts")]: [
			each(clauses(For("ig", ingresses), If(ig.spec.rules.isSet()), For("r", ig.spec.rules), If(r.host.isSet())), r.host),
		],
		healthy: gt(len(ingresses), 0),
		message: firstOf(each(If(eq(len(lbs), 0)), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), "'\n")), each(clauses(If(field(at(lbs, 0), "ip").isSet()), If(gt(len(hosts), 0))), fmt`Visiting URL: ${at(hosts, 0)}, IP: ${field(at(lbs, 0), "ip")}\n`), each(If(field(at(lbs, 0), "ip").isSet()), fmt`Host not specified, visit the cluster or load balancer in front of the cluster, IP: ${field(at(lbs, 0), "ip")}\n`), each(If(gt(len(hosts), 0)), fmt`Visiting URL: ${at(hosts, 0)}\n`), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	},
}));
