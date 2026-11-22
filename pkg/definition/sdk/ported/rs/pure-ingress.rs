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
	let k = local("k");
	let v = local("v");
	TraitDefinition {
		name: "pure-ingress",
		helpers: Some(obj! {
			// Clusters before 1.19 serve only the beta Ingress API.
			legacy => lt(ctx().get("clusterVersion").get("minor"), 19),
			ingressAPIVersion => cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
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
			Let("host") => cue("[if rules != _|_ if len(rules) > 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
			"message" => cue(r#"[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]"#),
		}.into(),
		..Default::default()
	}
	.publish()
}
