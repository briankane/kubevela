// collect-service-endpoints, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// collect_service_endpoints publishes collect-service-endpoints.
pub fn collect_service_endpoints() -> String {
	let portStr = hidden("portStr");
	let collect = QUERY_COLLECT_SERVICE_ENDPOINTS.result("collect");
	let endpoint = local("endpoint");
	let eps = local("eps");
	let eps_port_filtered = local("eps_port_filtered");
	let eps_port_name_filtered = local("eps_port_name_filtered");
	let outputs = local("outputs");
	let tmps = local("tmps");
	WorkflowStepDefinition {
		name: "collect-service-endpoints",
		imports: vec!["vela/builtin", "vela/query"],
		description: "Collect service endpoints for the application.".into(),
		params: decl(obj! {
			"name" => t::string().describe("Specify the name of the application").default_from(ctx().get("name")),
			"namespace" => t::string().describe("Specify the namespace of the application").default_from(ctx().get("namespace")),
			"components" => t::list(t::string()).describe("Filter the component of the endpoints").optional(),
			"port" => t::int().describe("Filter the port of the endpoints").optional(),
			"portName" => t::string().describe("Filter the port name of the endpoints").optional(),
			"outer" => t::bool().describe("Filter the endpoint that are only outer").optional(),
			"protocal" => t::one_of(&["http", "https"]).describe("The protocal of endpoint url").default("http"),
		}).into(),
		category: "Application Delivery".into(),
		idempotent: true.into(),
		run: obj! {
			"collect" => QUERY_COLLECT_SERVICE_ENDPOINTS.call_with(obj! {
				"app" => obj! {
					"name" => p("name"),
					"namespace" => p("namespace"),
					"filter" => obj! {
						If(p("components").is_set()) => obj! {
							"components" => p("components"),
						},
					},
				},
			}),
			"outputs" => obj! {
				"eps_port_name_filtered" => one_of!(list_type(any_type())).default(arr![]),
				If(p("portName").is_unset()) => obj! {
					"eps_port_name_filtered" => collect.returns().list(),
				},
				If(p("portName").is_set()) => obj! {
					"eps_port_name_filtered" => list_for(collect.returns().list(), |item| only_if(eq(p("portName"), item.get(["endpoint", "portName"])), item.clone())),
				},
				"eps_port_filtered" => one_of!(list_type(any_type())).default(arr![]),
				If(p("port").is_unset()) => obj! {
					"eps_port_filtered" => eps_port_name_filtered.clone(),
				},
				If(p("port").is_set()) => obj! {
					"eps_port_filtered" => list_for(eps_port_name_filtered.clone(), |epsPortNameFiltered| only_if(eq(p("port"), epsPortNameFiltered.get(["endpoint", "port"])), epsPortNameFiltered.clone())),
				},
				"eps" => eps_port_filtered.clone(),
				"endpoints" => one_of!(list_type(any_type())).default(arr![]),
				If(p("outer").is_set()) => obj! {
					"tmps" => list_for(eps.clone(), |ep| obj! {
							..ep.clone(),
							If(ep.get(["endpoint", "inner"]).is_unset()) => obj! {
								"outer" => true,
							},
							If(ep.get(["endpoint", "inner"]).is_set()) => obj! {
								"outer" => not(ep.get(["endpoint", "inner"])),
							},
						}),
					"endpoints" => list_for(tmps.clone(), |tmp| only_if(or(not(p("outer")), tmp.get("outer")), tmp.clone())),
				},
				If(p("outer").is_unset()) => obj! {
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
