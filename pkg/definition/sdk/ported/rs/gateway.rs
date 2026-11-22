// gateway, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// gateway publishes gateway.
pub fn gateway() -> String {
	let backend = def("Backend");
	let domain = def("Domain");
	let http = def("HTTP");
	let ingressAPIVersion = def("IngressAPIVersion");
	let legacy = def("Legacy");
	let port = def("port");
	let service_ = def("service");
	let hosts = local("hosts");
	let i = local("i");
	let ig = local("ig");
	let ingressName = local("ingressName");
	let ingresses = local("ingresses");
	let k = local("k");
	let lb = local("lb");
	let lbs = local("lbs");
	let r = local("r");
	let serviceName = local("serviceName");
	let suffix = local("suffix");
	let v = local("v");
	TraitDefinition {
		name: "gateway",
		helpers: Some(obj! {
			// Clusters before 1.19 serve only the beta Ingress API.
			legacy => lt(ctx().get("clusterVersion").get("minor"), 19),
			ingressAPIVersion => first_of!(each(If(legacy.clone()), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
			// The backend an Ingress path routes to, in the shape its API version takes.
			backend => obj! {
				service_ => string_type(),
				port => int_type(),
				If(legacy.clone()) => obj! {
					"serviceName" => service_.clone(),
					"servicePort" => port.clone(),
				},
				If(not(legacy.clone())) => obj! {
					"service" => obj! {
						"name" => service_.clone(),
						"port" => obj! {
							"number" => port.clone(),
						},
					},
				},
			},
			domain => all!(parameter_schema(), obj! {
				"type" => string_type(),
				"description" => "Specify the domain you want to expose",
			}),
			http => all!(parameter_schema(), obj! {
				"type" => map_type(int_type()),
				"required" => true,
				"description" => "Specify the mapping relationship between the http path and the workload port",
			}),
		}.into_value()),
		more: obj! {
			// a name suffixes every object, so several gateways can sit on one component
			Let("suffix") => first_of!(each(If(p("name").is_set()), add("-", p("name"))), ""),
			Let("serviceName") => one_of!(add(ctx().get("name"), suffix.clone())).default(p("existingServiceName")),
			Let("ingressName") => add(ctx().get("name"), suffix.clone()),
		},
		description: "Enable public web traffic for the component, the ingress API matches K8s v1.20+.".into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
		].into(),
		params: decl(obj! {
			"domain" => domain.clone(),
			"http" => http.clone(),
			"class" => t::string().describe("Specify the class of ingress to use").default("nginx"),
			"classInSpec" => t::bool().describe("Set ingress class in '.spec.ingressClassName' instead of 'kubernetes.io/ingress.class' annotation.").default(false),
			"secretName" => t::string().describe("Specify the secret name you want to quote to use tls.").optional(),
			"gatewayHost" => t::string().describe("Specify the host of the ingress gateway, which is used to generate the endpoints when the host is empty.").optional(),
			"name" => t::string().describe("Specify a unique name for this gateway, required to support multiple gateway traits on a component").optional(),
			"pathType" => t::one_of(&["ImplementationSpecific", "Prefix", "Exact"]).describe("Specify a pathType for the ingress rules, defaults to \"ImplementationSpecific\"").default("ImplementationSpecific"),
			"annotations" => param_of(map_type(string_type())).describe("Specify the annotations to be added to the ingress").optional(),
			"labels" => param_of(map_type(string_type())).describe("Specify the labels to be added to the ingress").optional(),
			"existingServiceName" => t::string().describe("If specified, use an existing Service rather than creating one").optional(),
		}).into(),
		outputs: obj! {
			key(add("service", suffix.clone())) => obj! {
				"when" => not(p("existingServiceName").is_set()),
				"resource" => service(obj! {
					"metadata" => obj! {
						"name" => serviceName.clone(),
					},
					"spec" => obj! {
						"selector" => obj! {
							LABEL_APP_COMPONENT => ctx().get("name"),
						},
						"ports" => arr![
							each(For("_, v", p("http")), obj! {
								"name" => add("port-", strconv::format_int(v.clone(), 10)),
								"port" => v.clone(),
								"targetPort" => v.clone(),
							}),
						],
					},
				}),
			},
			key(add("ingress", suffix.clone())) => obj! {
				"resource" => obj! {
					"apiVersion" => ingressAPIVersion.clone(),
					"kind" => "Ingress",
					"metadata" => obj! {
						"name" => ingressName.clone(),
						"annotations" => obj! {
							If(not(p("classInSpec"))) => obj! {
								"kubernetes.io/ingress.class" => p("class"),
							},
							If(p("gatewayHost").is_set()) => obj! {
								"ingress.controller/host" => p("gatewayHost"),
							},
							clauses!(If(p("annotations").is_set()), For("k, v", p("annotations"))) => obj! {
								key(fmt!("{}", k.clone())) => fmt!("{}", v.clone()),
							},
						},
						"labels" => obj! {
							clauses!(If(p("labels").is_set()), For("k, v", p("labels"))) => obj! {
								key(fmt!("{}", k.clone())) => fmt!("{}", v.clone()),
							},
						},
					},
					"spec" => obj! {
						If(p("classInSpec")) => obj! {
							"ingressClassName" => p("class"),
						},
						If(p("secretName").is_set()) => obj! {
							"tls" => arr![
								obj! {
									"hosts" => arr![
										p("domain"),
									],
									"secretName" => p("secretName"),
								},
							],
						},
						"rules" => arr![
							obj! {
								If(p("domain").is_set()) => obj! {
									"host" => p("domain"),
								},
								"http" => obj! {
									"paths" => arr![
										each(For("k, v", p("http")), obj! {
											"path" => k.clone(),
											"pathType" => p("pathType"),
											"backend" => all!(backend.clone(), obj! {
												service_ => serviceName.clone(),
												port => v.clone(),
											}),
										}),
									],
								},
							},
						],
					},
				},
			},
		}.into(),
		status: obj! {
			Let("ingresses") => arr![
				each(clauses!(For("i", ctx().get("outputs")), If(eq(i.get("kind"), "Ingress")), If(eq(i.get("metadata").get("name"), ingressName.clone()))), i.clone()),
			],
			Let("lbs") => arr![
				each(clauses!(For("ig", ingresses.clone()), If(ig.get("status").get("loadBalancer").get("ingress").is_set()), For("lb", ig.get("status").get("loadBalancer").get("ingress"))), lb.clone()),
			],
			Let("hosts") => arr![
				each(clauses!(For("ig", ingresses.clone()), If(ig.get("spec").get("rules").is_set()), For("r", ig.get("spec").get("rules")), If(r.get("host").is_set())), r.get("host")),
			],
			"healthy" => gt(len(ingresses.clone()), 0),
			"message" => first_of!(each(If(eq(len(lbs.clone()), 0)), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx().get("appName")), "'\n")), each(clauses!(If(field!(at(lbs.clone(), 0), "ip").is_set()), If(gt(len(hosts.clone()), 0))), fmt!("Visiting URL: {}, IP: {}\n", at(hosts.clone(), 0), field!(at(lbs.clone(), 0), "ip"))), each(If(field!(at(lbs.clone(), 0), "ip").is_set()), fmt!("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", field!(at(lbs.clone(), 0), "ip"))), each(If(gt(len(hosts.clone()), 0)), fmt!("Visiting URL: {}\n", at(hosts.clone(), 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
		}.into(),
		..Default::default()
	}
	.publish()
}
