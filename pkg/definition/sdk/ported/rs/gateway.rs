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
	let ingressName = local("ingressName");
	let ingresses = local("ingresses");
	let lbs = local("lbs");
	let serviceName = local("serviceName");
	let suffix = local("suffix");
	TraitDefinition {
		name: "gateway",
		helpers: Some(obj! {
			// Clusters before 1.19 serve only the beta Ingress API.
			legacy => lt(ctx().get(["clusterVersion", "minor"]), 19),
			ingressAPIVersion => first_of!(only_if(legacy.clone(), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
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
			domain => parameter_schema().with(obj! {
				"type" => string_type(),
				"description" => "Specify the domain you want to expose",
			}),
			http => parameter_schema().with(obj! {
				"type" => map_type(int_type()),
				"required" => true,
				"description" => "Specify the mapping relationship between the http path and the workload port",
			}),
		}.into_value()),
		more: obj! {
			// a name suffixes every object, so several gateways can sit on one component
			Let("suffix") => first_of!(only_if(p("name").is_set(), add("-", p("name"))), ""),
			Let("serviceName") => one_of!(add(ctx().get("name"), suffix.clone())).default(p("existingServiceName")),
			Let("ingressName") => add(ctx().get("name"), suffix.clone()),
		},
		description: "Enable public web traffic for the component, the ingress API matches K8s v1.20+.".into(),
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
				"when" => p("existingServiceName").is_unset(),
				"resource" => service(obj! {
					"metadata" => obj! {
						"name" => serviceName.clone(),
					},
					"spec" => obj! {
						"selector" => obj! {
							LABEL_APP_COMPONENT => ctx().get("name"),
						},
						"ports" => list_for_kv(p("http"), |key_, http2| obj! {
								"name" => add("port-", strconv::format_int(http2.clone(), 10)),
								"port" => http2.clone(),
								"targetPort" => http2.clone(),
							}),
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
							..only_if(p("annotations").is_set(), obj_for_kv(p("annotations"), |key_, annotation| obj! {
									key(fmt!("{}", key_.clone())) => fmt!("{}", annotation.clone()),
								})),
						},
						"labels" => obj! {
							..only_if(p("labels").is_set(), obj_for_kv(p("labels"), |key_, label| obj! {
									key(fmt!("{}", key_.clone())) => fmt!("{}", label.clone()),
								})),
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
									"paths" => list_for_kv(p("http"), |key_, http2| obj! {
											"path" => key_.clone(),
											"pathType" => p("pathType"),
											"backend" => backend.clone().with(obj! {
												service_ => serviceName.clone(),
												port => http2.clone(),
											}),
										}),
								},
							},
						],
					},
				},
			},
		}.into(),
		status: obj! {
			Let("ingresses") => list_for(ctx().get("outputs"), |output| only_if(eq(output.get("kind"), "Ingress"), only_if(eq(output.get(["metadata", "name"]), ingressName.clone()), output.clone()))),
			Let("lbs") => list_for(ingresses.clone(), |ingress| only_if(ingress.get(["status", "loadBalancer", "ingress"]).is_set(), then_for(ingress.get(["status", "loadBalancer", "ingress"]), |ingress2| ingress2.clone()))),
			Let("hosts") => list_for(ingresses.clone(), |ingress| only_if(ingress.get(["spec", "rules"]).is_set(), then_for(ingress.get(["spec", "rules"]), |rule| only_if(rule.get("host").is_set(), rule.get("host"))))),
			"healthy" => gt(len(ingresses.clone()), 0),
			"message" => first_of!(only_if(eq(len(lbs.clone()), 0), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx().get("appName")), "'\n")), only_if(field!(at(lbs.clone(), 0), "ip").is_set(), only_if(gt(len(hosts.clone()), 0), fmt!("Visiting URL: {}, IP: {}\n", at(hosts.clone(), 0), field!(at(lbs.clone(), 0), "ip")))), only_if(field!(at(lbs.clone(), 0), "ip").is_set(), fmt!("Host not specified, visit the cluster or load balancer in front of the cluster, IP: {}\n", field!(at(lbs.clone(), 0), "ip"))), only_if(gt(len(hosts.clone()), 0), fmt!("Visiting URL: {}\n", at(hosts.clone(), 0))), "Host not specified, visit the cluster or load balancer in front of the cluster\n"),
		}.into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
		].into(),
		..Default::default()
	}
	.publish()
}
