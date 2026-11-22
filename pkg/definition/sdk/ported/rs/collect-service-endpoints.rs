// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// collect_service_endpoints publishes collect-service-endpoints.
pub fn collect_service_endpoints() -> String {
	let portStr = hidden("portStr");
	let collect = local("collect");
	let endpoint = local("endpoint");
	let ep = local("ep");
	let eps = local("eps");
	let eps_port_filtered = local("eps_port_filtered");
	let eps_port_name_filtered = local("eps_port_name_filtered");
	let outputs = local("outputs");
	let tmps = local("tmps");
	WorkflowStepDefinition {
		name: "collect-service-endpoints",
		imports: vec!["vela/builtin", "vela/query"],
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
			"collect" => all!(QUERY_COLLECT_SERVICE_ENDPOINTS, obj! {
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
					"eps_port_name_filtered" => arr![
						each(clauses!(For("ep", collect.get("$returns").get("list")), If(eq(p("portName"), ep.get("endpoint").get("portName")))), ep.clone()),
					],
				},
				"eps_port_filtered" => one_of!(list_type(any_type())).default(arr![]),
				If(not(p("port").is_set())) => obj! {
					"eps_port_filtered" => eps_port_name_filtered.clone(),
				},
				If(p("port").is_set()) => obj! {
					"eps_port_filtered" => arr![
						each(clauses!(For("ep", eps_port_name_filtered.clone()), If(eq(p("port"), ep.get("endpoint").get("port")))), ep.clone()),
					],
				},
				"eps" => eps_port_filtered.clone(),
				"endpoints" => one_of!(list_type(any_type())).default(arr![]),
				If(p("outer").is_set()) => obj! {
					"tmps" => arr![
						each(For("ep", eps.clone()), obj! {
							embed() => ep.clone(),
							If(not(ep.get("endpoint").get("inner").is_set())) => obj! {
								"outer" => true,
							},
							If(ep.get("endpoint").get("inner").is_set()) => obj! {
								"outer" => not(ep.get("endpoint").get("inner")),
							},
						}),
					],
					"endpoints" => arr![
						each(clauses!(For("ep", tmps.clone()), If(or(not(p("outer")), ep.get("outer")))), ep.clone()),
					],
				},
				If(not(p("outer").is_set())) => obj! {
					"endpoints" => eps_port_filtered.clone(),
				},
			},
			"wait" => call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
				r#continue: as_val(gt(len(outputs.get("endpoints")), 0)),
				..Default::default()
			}),
			"value" => obj! {
				If(gt(len(outputs.get("endpoints")), 0)) => obj! {
					"endpoint" => field!(at(outputs.get("endpoints"), 0), "endpoint"),
					portStr => strconv::format_int(endpoint.get("port"), 10),
					"url" => fmt!("{}://{}:{}", p("protocal"), endpoint.get("host"), portStr.clone()),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
