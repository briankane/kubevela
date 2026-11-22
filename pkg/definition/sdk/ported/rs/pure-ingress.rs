// pure-ingress, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// pure_ingress publishes pure-ingress.
pub fn pure_ingress() -> String {
	Def {
		kind: "trait",
		name: "pure-ingress",
		helpers: Some(obj! {
			// Clusters before 1.19 serve only the beta Ingress API.
			"#Legacy" => cue("context.clusterVersion.minor < 19"),
			"#IngressAPIVersion" => cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
			// The backend an Ingress path routes to, in the shape its API version takes.
			"#Backend" => obj! {
				"#service" => cue("string"),
				"#port" => cue("int"),
				If(cue("#Legacy")) => obj! {
					"serviceName" => cue("#service"),
					"servicePort" => cue("#port"),
				},
				If(not(cue("#Legacy"))) => obj! {
					"service" => obj! {
						"name" => cue("#service"),
						"port" => obj! {
							"number" => cue("#port"),
						},
					},
				},
			},
			"#Domain" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue("string"),
				"description" => "Specify the domain you want to expose",
			}),
			"#HTTP" => all!(cue("definition.#Parameter"), obj! {
				"type" => cue(r#"{
	[string]: int
}"#),
				"required" => true,
				"description" => "Specify the mapping relationship between the http path and the workload port",
			}),
		}),
		spec: obj! {
			"description" => "Enable public web traffic for the component without creating a Service.",
			"labels" => obj! {
				"ui-hidden" => "true",
				"deprecated" => "true",
			},
			"podDisruptive" => false,
			"appliesTo" => arr![
				"*",
			],
			"conflictsWith" => arr![],
			"workloadRefPath" => "",
			"params" => decl(obj! {
				"domain" => raw_param("#Domain & {required: true}"),
				"http" => raw_param("#HTTP"),
			}),
			"outputs" => obj! {
				"ingress" => obj! {
					"resource" => obj! {
						"apiVersion" => cue("#IngressAPIVersion"),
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
												"path" => cue("k"),
												If(not(cue("#Legacy"))) => obj! {
													"pathType" => "ImplementationSpecific",
												},
												"backend" => all!(cue("#Backend"), obj! {
													"#service" => ctx().get("name"),
													"#port" => cue("v"),
												}),
											}),
										],
									},
								},
							],
						},
					},
				},
			},
			"status" => obj! {
				Let("lb") => ctx().get("outputs").get("ingress").get("status").get("loadBalancer"),
				Let("rules") => ctx().get("outputs").get("ingress").get("spec").get("rules"),
				Let("host") => cue("[if rules != _|_ if len(rules) > 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
				"message" => cue(r#"[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]"#),
			},
		},
		..Default::default()
	}
	.publish()
}
