// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// collect_service_endpoints publishes collect-service-endpoints.
pub fn collect_service_endpoints() -> String {
	let portStr = hidden("portStr");
	let collect = local("collect");
	let eps_port_filtered = local("eps_port_filtered");
	let eps_port_name_filtered = local("eps_port_name_filtered");
	WorkflowStepDefinition {
		name: "collect-service-endpoints",
		imports: vec!["strconv", "vela/builtin", "vela/query"],
		description: "Collect service endpoints for the application.".into(),
		category: "Application Delivery".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the application").default_from(ctx().get("name")),
			"namespace" => t::string().describe("Specify the namespace of the application").default_from(ctx().get("namespace")),
			"components" => t::list(t::string()).describe("Filter the component of the endpoints").optional(),
			"port" => t::int().describe("Filter the port of the endpoints").optional(),
			"portName" => t::string().describe("Filter the port name of the endpoints").optional(),
			"outer" => t::bool().describe("Filter the endpoint that are only outer").optional(),
			"protocal" => t::one_of(&["http", "https"]).describe("The protocal of endpoint url").default("http"),
		}).into(),
		run: obj! {
			"collect" => all!(cue("query.#CollectServiceEndpoints"), obj! {
				"$params" => obj! {
					"app" => obj! {
						"name" => p("name"),
						"namespace" => p("namespace"),
						"filter" => obj! {
							If(p("components").is_set()) => obj! {
								"components" => p("components"),
							},
						},
					},
				},
			}),
			"outputs" => obj! {
				"eps_port_name_filtered" => one_of!(list_type(any_type())).default(arr![]),
				If(not(p("portName").is_set())) => obj! {
					"eps_port_name_filtered" => collect.get("$returns").get("list"),
				},
				If(p("portName").is_set()) => obj! {
					"eps_port_name_filtered" => cue("[for ep in collect.$returns.list if params.portName.value == ep.endpoint.portName {ep}]"),
				},
				"eps_port_filtered" => one_of!(list_type(any_type())).default(arr![]),
				If(not(p("port").is_set())) => obj! {
					"eps_port_filtered" => eps_port_name_filtered.clone(),
				},
				If(p("port").is_set()) => obj! {
					"eps_port_filtered" => cue("[for ep in eps_port_name_filtered if params.port.value == ep.endpoint.port {ep}]"),
				},
				"eps" => eps_port_filtered.clone(),
				"endpoints" => one_of!(list_type(any_type())).default(arr![]),
				If(p("outer").is_set()) => obj! {
					"tmps" => cue(r#"[for ep in eps {
	ep
	if ep.endpoint.inner == _|_ {
		outer: true
	}
	if ep.endpoint.inner != _|_ {
		outer: !ep.endpoint.inner
	}
}]"#),
					"endpoints" => cue("[for ep in tmps if (!params.outer.value || ep.outer) {ep}]"),
				},
				If(not(p("outer").is_set())) => obj! {
					"endpoints" => eps_port_filtered.clone(),
				},
			},
			"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
				r#continue: cue("len(outputs.endpoints) > 0").into(),
				..Default::default()
			}),
			"value" => obj! {
				If(cue("len(outputs.endpoints) > 0")) => obj! {
					"endpoint" => cue("outputs.endpoints[0].endpoint"),
					portStr => cue("strconv.FormatInt(endpoint.port, 10)"),
					"url" => cue("\"\\(params.protocal.value)://\\(endpoint.host):\\(_portStr)\""),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
