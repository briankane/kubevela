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
private val ingressName = local("ingressName")
private val ingresses = local("ingresses")
private val lbs = local("lbs")
private val serviceName = local("serviceName")
private val suffix = local("suffix")

/** gateway publishes gateway. */
fun gateway(): String = defineTrait(
	name = "gateway",
	helpers = obj(
		// Clusters before 1.19 serve only the beta Ingress API.
		legacy to lt(ctx["clusterVersion", "minor"], 19),
		ingressAPIVersion to firstOf(onlyIf(legacy, "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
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
		domain to parameterSchema.with(obj(
			"type" to stringType,
			"description" to "Specify the domain you want to expose",
		)),
		http to parameterSchema.with(obj(
			"type" to mapType(intType),
			"required" to true,
			"description" to "Specify the mapping relationship between the http path and the workload port",
		)),
	),
	more = obj(
		// a name suffixes every object, so several gateways can sit on one component
		Let("suffix") to firstOf(onlyIf(p("name").isSet(), add("-", p("name"))), ""),
		Let("serviceName") to oneOf(add(ctx["name"], suffix)).default(p("existingServiceName")),
		Let("ingressName") to add(ctx["name"], suffix),
	),
	description = "Enable public web traffic for the component, the ingress API matches K8s v1.20+.",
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
			"when" to p("existingServiceName").isUnset(),
			"resource" to service(obj(
				"metadata" to obj(
					"name" to serviceName,
				),
				"spec" to obj(
					"selector" to obj(
						labelAppComponent to ctx["name"],
					),
					"ports" to listForKV(p("http"), { key_, http2 -> obj(
							"name" to add("port-", strconv.formatInt(http2, 10)),
							"port" to http2,
							"targetPort" to http2,
						) }),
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
						spread(onlyIf(p("annotations").isSet(), objForKV(p("annotations"), { key_, annotation -> obj(
								key(fmt("{}", key_)) to fmt("{}", annotation),
							) }))),
					),
					"labels" to obj(
						spread(onlyIf(p("labels").isSet(), objForKV(p("labels"), { key_, label -> obj(
								key(fmt("{}", key_)) to fmt("{}", label),
							) }))),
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
								"paths" to listForKV(p("http"), { key_, http2 -> obj(
										"path" to key_,
										"pathType" to p("pathType"),
										"backend" to backend.with(obj(
											service_ to serviceName,
											port to http2,
										)),
									) }),
							),
						),
					),
				),
			),
		),
	),
	status = obj(
		Let("ingresses") to listFor(ctx["outputs"], { output -> onlyIf(eq(output["kind"], "Ingress"), onlyIf(eq(output["metadata", "name"], ingressName), output)) }),
		Let("lbs") to listFor(ingresses, { ingress -> onlyIf(ingress["status", "loadBalancer", "ingress"].isSet(), thenFor(ingress["status", "loadBalancer", "ingress"], { ingress2 -> ingress2 })) }),
		Let("hosts") to listFor(ingresses, { ingress -> onlyIf(ingress["spec", "rules"].isSet(), thenFor(ingress["spec", "rules"], { rule -> onlyIf(rule["host"].isSet(), rule["host"]) })) }),
		"healthy" to gt(len(ingresses), 0),
		"message" to firstOf(onlyIf(eq(len(lbs), 0), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx["appName"]), "'\n")), onlyIf(field(at(lbs, 0), "ip").isSet(), onlyIf(gt(len(hosts), 0), fmt("Visiting URL: {}, IP: {}\n", at(hosts, 0), field(at(lbs, 0), "ip")))), onlyIf(field(at(lbs, 0), "ip").isSet(), fmt("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", field(at(lbs, 0), "ip"))), onlyIf(gt(len(hosts), 0), fmt("Visiting URL: {}\n", at(hosts, 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
	),
	podDisruptive = false,
	appliesTo = arr(
		"deployments.apps",
		"statefulsets.apps",
		"daemonsets.apps",
	),
)
