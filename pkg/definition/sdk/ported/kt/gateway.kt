// gateway, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

private val backend = def("Backend")
private val domain = def("Domain")
private val http = def("HTTP")
private val ingressAPIVersion = def("IngressAPIVersion")
private val legacy = def("Legacy")
private val port = def("port")
private val service_ = def("service")
private val hosts = local("hosts")
private val i = local("i")
private val ig = local("ig")
private val ingressName = local("ingressName")
private val ingresses = local("ingresses")
private val k = local("k")
private val lb = local("lb")
private val lbs = local("lbs")
private val r = local("r")
private val serviceName = local("serviceName")
private val suffix = local("suffix")
private val v_ = local("v")

/** gateway publishes gateway. */
fun gateway(): String = defineTrait(
	name = "gateway",
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		legacy to lt(ctx["clusterVersion"]["minor"], 19),
		ingressAPIVersion to firstOf(each(If(legacy), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		backend to obj(
			service_ to stringType,
			port to intType,
			If(legacy) to obj(
				"serviceName" to service_,
				"servicePort" to port,
			),
			If(not(legacy)) to obj(
				"service" to obj(
					"name" to service_,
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
	outputs = obj(
		key(add("service", suffix)) to obj(
			"when" to not(p("existingServiceName").isSet()),
			"resource" to service(obj(
				"metadata" to obj(
					"name" to serviceName,
				),
				"spec" to obj(
					"selector" to obj(
						labelAppComponent to ctx["name"],
					),
					"ports" to arr(
						each(For("_, v", p("http")), obj(
							"name" to add("port-", strconv.formatInt(v_, 10)),
							"port" to v_,
							"targetPort" to v_,
						)),
					),
				),
			)),
		),
		key(add("ingress", suffix)) to obj(
			"resource" to obj(
				"apiVersion" to ingressAPIVersion,
				"kind" to "Ingress",
				"metadata" to obj(
					"name" to ingressName,
					"annotations" to obj(
						If(not(p("classInSpec"))) to obj(
							"kubernetes.io/ingress.class" to p("class"),
						),
						If(p("gatewayHost").isSet()) to obj(
							"ingress.controller/host" to p("gatewayHost"),
						),
						clauses(If(p("annotations").isSet()), For("k, v", p("annotations"))) to obj(
							key(fmt("{}", k)) to fmt("{}", v_),
						),
					),
					"labels" to obj(
						clauses(If(p("labels").isSet()), For("k, v", p("labels"))) to obj(
							key(fmt("{}", k)) to fmt("{}", v_),
						),
					),
				),
				"spec" to obj(
					If(p("classInSpec")) to obj(
						"ingressClassName" to p("class"),
					),
					If(p("secretName").isSet()) to obj(
						"tls" to arr(
							obj(
								"hosts" to arr(
									p("domain"),
								),
								"secretName" to p("secretName"),
							),
						),
					),
					"rules" to arr(
						obj(
							If(p("domain").isSet()) to obj(
								"host" to p("domain"),
							),
							"http" to obj(
								"paths" to arr(
									each(For("k, v", p("http")), obj(
										"path" to k,
										"pathType" to p("pathType"),
										"backend" to all(backend, obj(
											service_ to serviceName,
											port to v_,
										)),
									)),
								),
							),
						),
					),
				),
			),
		),
	),
	status = obj(
		Let("ingresses") to arr(
			each(clauses(For("i", ctx["outputs"]), If(eq(i["kind"], "Ingress")), If(eq(i["metadata"]["name"], ingressName))), i),
		),
		Let("lbs") to arr(
			each(clauses(For("ig", ingresses), If(ig["status"]["loadBalancer"]["ingress"].isSet()), For("lb", ig["status"]["loadBalancer"]["ingress"])), lb),
		),
		Let("hosts") to arr(
			each(clauses(For("ig", ingresses), If(ig["spec"]["rules"].isSet()), For("r", ig["spec"]["rules"]), If(r["host"].isSet())), r["host"]),
		),
		"healthy" to gt(len(ingresses), 0),
		"message" to firstOf(each(If(eq(len(lbs), 0)), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx["appName"]), "'\n")), each(clauses(If(field(at(lbs, 0), "ip").isSet()), If(gt(len(hosts), 0))), fmt("Visiting URL: {}, IP: {}\n", at(hosts, 0), field(at(lbs, 0), "ip"))), each(If(field(at(lbs, 0), "ip").isSet()), fmt("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", field(at(lbs, 0), "ip"))), each(If(gt(len(hosts), 0)), fmt("Visiting URL: {}\n", at(hosts, 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	),
)
