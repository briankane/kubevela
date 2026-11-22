// expose, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;

/// expose publishes expose.
pub fn expose() -> String {
	let name = hidden("name");
	let ip = local("ip");
	let p_ = local("p");
	let svc = local("svc");
	let v = local("v");
	TraitDefinition {
		name: "expose",
		description: "Expose port to enable web traffic for your component.".into(),
		pod_disruptive: false.into(),
		stage: "PostDispatch".into(),
		applies_to: arr![
			"deployments.apps",
			"statefulsets.apps",
		].into(),
		params: decl(obj! {
			"port" => t::list(t::int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
			"ports" => param_of(list_type(obj! {
			Doc("port") => usage("Number of port to expose on the pod's IP address"),
			"port" => int_type(),
			Doc(optional("name")) => usage("Name of the port"),
			optional("name") => string_type(),
			Doc("protocol") => usage("Protocol for port. Must be UDP, TCP, or SCTP"),
			"protocol" => one_of!("UDP", "SCTP").default("TCP"),
			Doc(optional("nodePort")) => usage("exposed node port. Only Valid when exposeType is NodePort"),
			optional("nodePort") => int_type(),
		})).describe("Specify portsyou want customer traffic sent to").optional(),
			"annotations" => param_of(map_type(string_type())).describe("Specify the annotations of the exposed service"),
			"matchLabels" => param_of(map_type(string_type())).optional(),
			"type" => t::one_of(&["ClusterIP", "NodePort", "LoadBalancer", "ExternalName"]).describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
		}).into(),
		outputs: obj! {
			"service" => obj! {
				"resource" => service(obj! {
					"metadata" => obj! {
						"name" => ctx().get("name"),
						"annotations" => p("annotations"),
					},
					"spec" => obj! {
						If(not(p("matchLabels").is_set())) => obj! {
							"selector" => obj! {
								LABEL_APP_COMPONENT => ctx().get("name"),
							},
						},
						If(p("matchLabels").is_set()) => obj! {
							"selector" => p("matchLabels"),
						},
						clauses!(If(p("port").is_set()), If(not(p("ports").is_set()))) => obj! {
							"ports" => arr![
								each(For("p", p("port")), obj! {
									"name" => add("port-", strconv::format_int(p_.clone(), 10)),
									"port" => p_.clone(),
									"targetPort" => p_.clone(),
								}),
							],
						},
						If(p("ports").is_set()) => obj! {
							"ports" => arr![
								each(For("v", p("ports")), obj! {
									"port" => v.get("port"),
									"targetPort" => v.get("port"),
									If(v.get("name").is_set()) => obj! {
										"name" => v.get("name"),
									},
									If(not(v.get("name").is_set())) => obj! {
										name => add("port-", strconv::format_int(v.get("port"), 10)),
										"name" => string_type().default(name.clone()),
										If(ne(v.get("protocol"), "TCP")) => obj! {
											"name" => add(add(name.clone(), "-"), strings::to_lower(v.get("protocol"))),
										},
									},
									clauses!(If(v.get("nodePort").is_set()), If(eq(p("type"), "NodePort"))) => obj! {
										"nodePort" => v.get("nodePort"),
									},
									If(v.get("protocol").is_set()) => obj! {
										"protocol" => v.get("protocol"),
									},
								}),
							],
						},
						"type" => p("type"),
					},
				}),
			},
		}.into(),
		status: obj! {
			Let("svc") => ctx().get("outputs").get("service"),
			Let("ip") => first_of!(each(If(cue("svc.status.loadBalancer.ingress[0].ip").is_set()), cue("svc.status.loadBalancer.ingress[0].ip")), ""),
			"healthy" => or(ne(svc.get("spec").get("type"), "LoadBalancer"), ne(ip.clone(), "")),
			"message" => first_of!(each(If(eq(svc.get("spec").get("type"), "ClusterIP")), fmt!("ClusterIP: {}", svc.get("spec").get("clusterIP"))), each(If(and(eq(svc.get("spec").get("type"), "LoadBalancer"), ne(ip.clone(), ""))), fmt!("ExternalIP: {}", ip.clone())), each(If(eq(svc.get("spec").get("type"), "LoadBalancer")), "ExternalIP: Pending"), ""),
		}.into(),
		..Default::default()
	}
	.publish()
}
