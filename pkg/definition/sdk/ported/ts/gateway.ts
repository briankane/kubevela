// gateway, generated from its CUE by structured.GenerateSDK.
import { add, at, context, decl, def, eq, field, firstOf, fmt, gt, If, intType, key, labelAppComponent, len, Let, listFor, listForKV, local, lt, mapType, not, objForKV, oneOf, onlyIf, parameterSchema, paramOf, paramRefs, spread, stringType, t, thenFor } from "../../ts/typed";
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
const ingressName = local("ingressName");
const ingresses = local("ingresses");
const lbs = local("lbs");
const serviceName = local("serviceName");
const suffix = local("suffix");

console.log(defineTrait({
	name: "gateway",
	helpers: {
		// Clusters before 1.19 serve only the beta Ingress API.
		[legacy]: lt(ctx.clusterVersion.minor, 19),
		[ingressAPIVersion]: firstOf(onlyIf(legacy, "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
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
	more: {
		// a name suffixes every object, so several gateways can sit on one component
		[Let("suffix")]: firstOf(onlyIf(p.name.isSet(), add("-", p.name)), ""),
		[Let("serviceName")]: oneOf(add(ctx.name, suffix)).default(p.existingServiceName),
		[Let("ingressName")]: add(ctx.name, suffix),
	},
	description: "Enable public web traffic for the component, the ingress API matches K8s v1.20+.",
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
			when: p.existingServiceName.isUnset(),
			resource: service({
				metadata: {
					name: serviceName,
				},
				spec: {
					selector: {
						[labelAppComponent]: ctx.name,
					},
					ports: listForKV(p.http, (key_, http2) => ({
							name: add("port-", strconv.formatInt(http2, 10)),
							port: http2,
							targetPort: http2,
						})),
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
						...spread(onlyIf(p.annotations.isSet(), objForKV(p.annotations, (key_, annotation) => ({
								[key(fmt`${key_}`)]: fmt`${annotation}`,
							})))),
					},
					labels: {
						...spread(onlyIf(p.labels.isSet(), objForKV(p.labels, (key_, label) => ({
								[key(fmt`${key_}`)]: fmt`${label}`,
							})))),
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
								paths: listForKV(p.http, (key_, http2) => ({
										path: key_,
										pathType: p.pathType,
										backend: backend.with({
											[service_]: serviceName,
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
		[Let("ingresses")]: listFor(ctx.outputs, (output) => onlyIf(eq(output.kind, "Ingress"), onlyIf(eq(output.metadata.name, ingressName), output))),
		[Let("lbs")]: listFor(ingresses, (ingress) => onlyIf(ingress.status.loadBalancer.ingress.isSet(), thenFor(ingress.status.loadBalancer.ingress, (ingress2) => ingress2))),
		[Let("hosts")]: listFor(ingresses, (ingress) => onlyIf(ingress.spec.rules.isSet(), thenFor(ingress.spec.rules, (rule) => onlyIf(rule.host.isSet(), rule.host)))),
		healthy: gt(len(ingresses), 0),
		message: firstOf(onlyIf(eq(len(lbs), 0), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), "'\n")), onlyIf(field(at(lbs, 0), "ip").isSet(), onlyIf(gt(len(hosts), 0), fmt`Visiting URL: ${at(hosts, 0)}, IP: ${field(at(lbs, 0), "ip")}\n`)), onlyIf(field(at(lbs, 0), "ip").isSet(), fmt`Host not specified, visit the cluster or load balancer in front of the cluster, IP: ${field(at(lbs, 0), "ip")}\n`), onlyIf(gt(len(hosts), 0), fmt`Visiting URL: ${at(hosts, 0)}\n`), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	},
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	],
}));
