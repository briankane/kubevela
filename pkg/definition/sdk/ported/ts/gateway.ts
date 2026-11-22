// gateway, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, intType, Let, ne, not, or, parameterSchema, paramRefs, rawParam, stringType, t } from "../../ts/typed";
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

console.log(defineTrait({
	name: "gateway",
	imports: ["strconv"],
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
	more: {
		// a name suffixes every object, so several gateways can sit on one component
		[Let("suffix")]: cue("[if params.name.value != _|_ {\"-\" + params.name.value}, \"\"][0]"),
		[Let("serviceName")]: cue("*params.existingServiceName.value | context.name+suffix"),
		[Let("ingressName")]: cue("context.name + suffix"),
	},
	description: "Enable public web traffic for the component, the ingress API matches K8s v1.20+.",
	podDisruptive: false,
	appliesTo: [
		"deployments.apps",
		"statefulsets.apps",
	],
	params: decl({
		"domain": rawParam("#Domain"),
		"http": rawParam("#HTTP"),
		"class": t.string().describe("Specify the class of ingress to use").default("nginx"),
		"classInSpec": t.bool().describe("Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation.").default(false),
		"secretName": t.string().describe("Specify the secret name you want to quote to use tls.").optional(),
		"gatewayHost": t.string().describe("Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty.").optional(),
		"name": t.string().describe("Specify a unique name for this gateway, required to support multiple gateway traits on a component").optional(),
		"pathType": t.enum("ImplementationSpecific", "Prefix", "Exact").describe("Specify a pathType for the ingress rules, defaults to \"ImplementationSpecific\"").default("ImplementationSpecific"),
		"annotations": t.cue(String.raw`{
	[string]: string
}`).describe("Specify the annotations to be added to the ingress").optional(),
		"labels": t.cue(String.raw`{
	[string]: string
}`).describe("Specify the labels to be added to the ingress").optional(),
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
		[Let("ingresses")]: cue("[for i in context.outputs if i.kind == \"Ingress\" if i.metadata.name == ingressName {i}]"),
		[Let("lbs")]: cue("[for ig in ingresses if ig.status.loadBalancer.ingress != _|_ for lb in ig.status.loadBalancer.ingress {lb}]"),
		[Let("hosts")]: cue("[for ig in ingresses if ig.spec.rules != _|_ for r in ig.spec.rules if r.host != _|_ {r.host}]"),
		healthy: cue("len(ingresses) \u003e 0"),
		message: cue(String.raw`[
	if len(lbs) == 0 {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + "'\n"},
	if lbs[0].ip != _|_ if len(hosts) > 0 {"Visiting URL: \(hosts[0]), IP: \(lbs[0].ip)\n"},
	if lbs[0].ip != _|_ {"Host not specified, visit the cluster or load balancer in front of the cluster, IP: \(lbs[0].ip)\n"},
	if len(hosts) > 0 {"Visiting URL: \(hosts[0])\n"},
	"Host not specified, visit the cluster or load balancer in front of the cluster\n",
][0]`),
	},
}));
