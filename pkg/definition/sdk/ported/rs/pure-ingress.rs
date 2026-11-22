// pure-ingress, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// pure_ingress publishes pure-ingress.
pub fn pure_ingress() -> String {
	let backend = def("Backend");
	let domain = def("Domain");
	let http = def("HTTP");
	let ingressAPIVersion = def("IngressAPIVersion");
	let legacy = def("Legacy");
	let port = def("port");
	let service = def("service");
	let host = local("host");
	let k = local("k");
	let lb = local("lb");
	let rules = local("rules");
	let v = local("v");
	TraitDefinition {
		name: "pure-ingress",
		helpers: Some(obj! {
			// Clusters before 1.19 serve only the beta Ingress API.
			legacy => lt(ctx().get("clusterVersion").get("minor"), 19),
			ingressAPIVersion => first_of!(each(If(legacy.clone()), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
			// The backend an Ingress path routes to, in the shape its API version takes.
			backend => obj! {
				service => string_type(),
				port => int_type(),
				If(legacy.clone()) => obj! {
					"serviceName" => service.clone(),
					"servicePort" => port.clone(),
				},
				If(not(legacy.clone())) => obj! {
					"service" => obj! {
						"name" => service.clone(),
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
		description: "Enable public web traffic for the component without creating a Service.".into(),
		labels: obj! {
			"ui-hidden" => "true",
			"deprecated" => "true",
		}.into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"*",
		].into(),
		conflicts_with: arr![].into(),
		workload_ref_path: "".into(),
		params: decl(obj! {
			"domain" => all!(domain.clone(), obj! {
				"required" => true,
			}),
			"http" => http.clone(),
		}).into(),
		outputs: obj! {
			"ingress" => obj! {
				"resource" => obj! {
					"apiVersion" => ingressAPIVersion.clone(),
					"kind" => "Ingress",
					"metadata" => obj! {
						"name" => ctx().get("name"),
					},
					"spec" => obj! {
						"rules" => arr![
							obj! {
								"host" => p("domain"),
								"http" => obj! {
									"paths" => arr![
										each(For("k, v", p("http")), obj! {
											"path" => k.clone(),
											If(not(legacy.clone())) => obj! {
												"pathType" => "ImplementationSpecific",
											},
											"backend" => all!(backend.clone(), obj! {
												service => ctx().get("name"),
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
			Let("lb") => ctx().get("outputs").get("ingress").get("status").get("loadBalancer"),
			Let("rules") => ctx().get("outputs").get("ingress").get("spec").get("rules"),
			Let("host") => first_of!(each(clauses!(If(rules.clone().is_set()), If(gt(len(rules.clone()), 0)), If(field!(at(rules.clone(), 0), "host").is_set())), field!(at(rules.clone(), 0), "host")), ""),
			"message" => first_of!(each(If(not(lb.get("ingress").is_set())), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx().get("appName")), " --route'\n")), each(clauses!(If(lb.get("ingress").is_set()), If(gt(len(lb.get("ingress")), 0)), If(field!(at(lb.get("ingress"), 0), "ip").is_set())), add(add(add("Visiting URL: ", host.clone()), ", IP: "), field!(at(lb.get("ingress"), 0), "ip"))), each(clauses!(If(lb.get("ingress").is_set()), If(gt(len(lb.get("ingress")), 0))), add("Visiting URL: ", host.clone()))),
		}.into(),
		..Default::default()
	}
	.publish()
}
