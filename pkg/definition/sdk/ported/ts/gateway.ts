// gateway, generated from its CUE by structured.GenerateSDK.
import { add, all, and, at, call, Clause, context, cue, decl, def, Doc, each, eq, firstOf, fmt, For, gt, If, intType, len, Let, local, lt, mapType, ne, not, oneOf, or, parameterSchema, paramOf, paramRefs, rawParam, stringType, t } from "../../ts/typed";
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
const hosts = local("hosts");
const i = local("i");
const ingresses = local("ingresses");
const lb = local("lb");
const lbs = local("lbs");
const r = local("r");
const suffix = local("suffix");

console.log(defineTrait({
	name: "gateway",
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
	outputs: all(cue(String.raw`{
	("service" + suffix): {
		when: params.existingServiceName.value == _|_
		resource: {
			apiVersion: "v1"
			kind:       "Service"
			metadata: name: serviceName
			spec: {
				selector: "app.oam.dev/component": context.name
				ports: [for _, v in params.http.value {
					name:       "port-" + strconv.FormatInt(v, 10)
					port:       v
					targetPort: v
				}]
			}
		}
	}
}`), cue(String.raw`{
	("ingress" + suffix): resource: {
		apiVersion: #IngressAPIVersion
		kind:       "Ingress"
		metadata: {
			name: ingressName
			annotations: {
				if !params.classInSpec.value {
					"kubernetes.io/ingress.class": params.class.value
				}
				if params.gatewayHost.value != _|_ {
					"ingress.controller/host": params.gatewayHost.value
				}
				if params.annotations.value != _|_ for k, v in params.annotations.value {
					"\(k)": "\(v)"
				}
			}
			labels: {
				if params.labels.value != _|_ for k, v in params.labels.value {
					"\(k)": "\(v)"
				}
			}
		}
		spec: {
			if params.classInSpec.value {
				ingressClassName: params.class.value
			}
			if params.secretName.value != _|_ {
				tls: [{
					hosts: [params.domain.value]
					secretName: params.secretName.value
				}]
			}
			rules: [{
				if params.domain.value != _|_ {
					host: params.domain.value
				}
				http: paths: [for k, v in params.http.value {
					path:     k
					pathType: params.pathType.value
					backend: #Backend & {#service: serviceName, #port: v}
				}]
			}]
		}
	}
}`)),
	status: {
		[Let("ingresses")]: [
			each(Clause("for i in context.outputs if i.kind == \"Ingress\" if i.metadata.name == ingressName"), i),
		],
		[Let("lbs")]: [
			each(Clause("for ig in ingresses if ig.status.loadBalancer.ingress != _|_ for lb in ig.status.loadBalancer.ingress"), lb),
		],
		[Let("hosts")]: [
			each(Clause("for ig in ingresses if ig.spec.rules != _|_ for r in ig.spec.rules if r.host != _|_"), r.host),
		],
		healthy: gt(len(ingresses), 0),
		message: firstOf(each(If(eq(len(lbs), 0)), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx.appName), "'\n")), each(Clause("if lbs[0].ip != _|_ if len(hosts) \u003e 0"), fmt`Visiting URL: ${at(hosts, 0)}, IP: ${cue("lbs[0].ip")}\n`), each(If(cue("lbs[0].ip").isSet()), fmt`Host not specified, visit the cluster or load balancer in front of the cluster, IP: ${cue("lbs[0].ip")}\n`), each(If(gt(len(hosts), 0)), fmt`Visiting URL: ${at(hosts, 0)}\n`), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	},
}));
