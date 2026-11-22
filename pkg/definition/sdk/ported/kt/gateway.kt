// gateway, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val backend = def("Backend")
private val domain = def("Domain")
private val http = def("HTTP")
private val ingressAPIVersion = def("IngressAPIVersion")
private val legacy = def("Legacy")
private val port = def("port")
private val service = def("service")
private val hosts = local("hosts")
private val i = local("i")
private val ingresses = local("ingresses")
private val lb = local("lb")
private val lbs = local("lbs")
private val r = local("r")
private val suffix = local("suffix")

/** gateway publishes gateway. */
fun gateway(): String = defineTrait(
	name = "gateway",
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		legacy to lt(ctx["clusterVersion"]["minor"], 19),
		ingressAPIVersion to firstOf(each(If(legacy), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		backend to obj(
			service to stringType,
			port to intType,
			If(legacy) to obj(
				"serviceName" to service,
				"servicePort" to port,
			),
			If(not(legacy)) to obj(
				"service" to obj(
					"name" to service,
					"port" to obj(
						"number" to port,
					),
				),
			),
		),
		domain to all(parameterSchema, obj(
			"type" to stringType,
			"description" to "Specify the domain you want to expose",
		)),
		http to all(parameterSchema, obj(
			"type" to mapType(intType),
			"required" to true,
			"description" to "Specify the mapping relationship between the http path and the workload port",
		)),
	),
	more = obj(
		// a name suffixes every object, so several gateways can sit on one component
		Let("suffix") to firstOf(each(If(p("name").isSet()), add("-", p("name"))), ""),
		Let("serviceName") to oneOf(add(ctx["name"], suffix)).default(p("existingServiceName")),
		Let("ingressName") to add(ctx["name"], suffix),
	),
	description = "Enable public web traffic for the component, the ingress API matches K8s v1.20+.",
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
	),
	params = decl(obj(
		"domain" to domain,
		"http" to http,
		"class" to t.string().describe("Specify the class of ingress to use").default("nginx"),
		"classInSpec" to t.bool().describe("Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation.").default(false),
		"secretName" to t.string().describe("Specify the secret name you want to quote to use tls.").optional(),
		"gatewayHost" to t.string().describe("Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty.").optional(),
		"name" to t.string().describe("Specify a unique name for this gateway, required to support multiple gateway traits on a component").optional(),
		"pathType" to t.enum("ImplementationSpecific", "Prefix", "Exact").describe("Specify a pathType for the ingress rules, defaults to \"ImplementationSpecific\"").default("ImplementationSpecific"),
		"annotations" to paramOf(mapType(stringType)).describe("Specify the annotations to be added to the ingress").optional(),
		"labels" to paramOf(mapType(stringType)).describe("Specify the labels to be added to the ingress").optional(),
		"existingServiceName" to t.string().describe("If specified, use an existing Service rather than creating one").optional(),
	)),
	outputs = all(cue("""{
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
}"""), cue("""{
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
}""")),
	status = obj(
		Let("ingresses") to arr(
			each(Clause("for i in context.outputs if i.kind == \"Ingress\" if i.metadata.name == ingressName"), i),
		),
		Let("lbs") to arr(
			each(Clause("for ig in ingresses if ig.status.loadBalancer.ingress != _|_ for lb in ig.status.loadBalancer.ingress"), lb),
		),
		Let("hosts") to arr(
			each(Clause("for ig in ingresses if ig.spec.rules != _|_ for r in ig.spec.rules if r.host != _|_"), r["host"]),
		),
		"healthy" to gt(len(ingresses), 0),
		"message" to firstOf(each(If(eq(len(lbs), 0)), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx["appName"]), "'\n")), each(Clause("if lbs[0].ip != _|_ if len(hosts) > 0"), fmt("Visiting URL: {}, IP: {}\n", at(hosts, 0), cue("lbs[0].ip"))), each(If(cue("lbs[0].ip").isSet()), fmt("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", cue("lbs[0].ip"))), each(If(gt(len(hosts), 0)), fmt("Visiting URL: {}\n", at(hosts, 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	),
)
