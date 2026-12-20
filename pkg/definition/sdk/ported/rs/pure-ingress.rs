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
	let lb = local("lb");
	let rules = local("rules");
	TraitDefinition {
		name: "pure-ingress",
		helpers: Some(obj! {
			// Clusters before 1.19 serve only the beta Ingress API.
			legacy => lt(ctx().get(["clusterVersion", "minor"]), 19),
			ingressAPIVersion => first_of!(only_if(legacy.clone(), "networking.k8s.io/v1beta1"), "networking.k8s.io/v1"),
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
		description: "Enable public web traffic for the component without creating a Service.".into(),
		labels: obj! {
			"ui-hidden" => "true",
			"definition.oam.dev/deprecated" => "true",
			"definition.oam.dev/permit-deprecated-usage" => "true",
		}.into(),
		params: decl(obj! {
			"domain" => domain.clone().with(obj! {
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
									"paths" => list_for_kv(p("http"), |key_, http2| obj! {
											"path" => key_.clone(),
											If(not(legacy.clone())) => obj! {
												"pathType" => "ImplementationSpecific",
											},
											"backend" => backend.clone().with(obj! {
												service => ctx().get("name"),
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
			Let("lb") => ctx().get(["outputs", "ingress", "status", "loadBalancer"]),
			Let("rules") => ctx().get(["outputs", "ingress", "spec", "rules"]),
			Let("host") => first_of!(only_if(rules.clone().is_set(), only_if(gt(len(rules.clone()), 0), only_if(field!(at(rules.clone(), 0), "host").is_set(), field!(at(rules.clone(), 0), "host")))), ""),
			"message" => first_of!(only_if(lb.get("ingress").is_unset(), add(add("No loadBalancer found, visiting by using 'vela port-forward ", ctx().get("appName")), " --route'\n")), only_if(lb.get("ingress").is_set(), only_if(gt(len(lb.get("ingress")), 0), only_if(field!(at(lb.get("ingress"), 0), "ip").is_set(), add(add(add("Visiting URL: ", host.clone()), ", IP: "), field!(at(lb.get("ingress"), 0), "ip"))))), only_if(lb.get("ingress").is_set(), only_if(gt(len(lb.get("ingress")), 0), add("Visiting URL: ", host.clone())))),
		}.into(),
		pod_disruptive: false.into(),
		applies_to: arr![
			"*",
		].into(),
		conflicts_with: arr![].into(),
		workload_ref_path: "".into(),
		..Default::default()
	}
	.publish()
}
