// check-metrics, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// check_metrics publishes check-metrics.
pub fn check_metrics() -> String {
	let check = local("check");
	WorkflowStepDefinition {
		name: "check-metrics",
		imports: vec!["vela/builtin", "vela/metrics"],
		description: "Verify application's metrics".into(),
		category: "Application Delivery".into(),
		labels: obj! {
			"catalog" => "Delivery",
		}.into(),
		params: decl(obj! {
			"query" => t::string().describe("Query is a raw prometheus query to perform"),
			"metricEndpoint" => t::string().describe("The HTTP address and port of the prometheus server").default("http://prometheus-server.o11y-system.svc:9090").optional(),
			"condition" => t::string().describe("Condition is an expression which determines if a measurement is considered successful. eg: >=0.95"),
			"duration" => t::string().describe("Duration defines the duration of time required for this step to be considered successful.").default("5m").optional(),
			"failDuration" => t::string().describe("FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed.").default("2m").optional(),
		}).into(),
		run: obj! {
			"check" => call(METRICS_PROM_CHECK, MetricsPromCheckParams {
				query: p("query").into(),
				metric_endpoint: as_val(or_else(p("metricEndpoint"), "http://prometheus-server.o11y-system.svc:9090")),
				condition: p("condition").into(),
				duration: as_val(or_else(p("duration"), "5m")),
				fail_duration: as_val(or_else(p("failDuration"), "2m")),
				..Default::default()
			}),
			"fail" => obj! {
				If(check.get("$returns").get("failed").is_set()) => obj! {
					If(eq(check.get("$returns").get("failed"), true)) => obj! {
						"breakWorkflow" => call(BUILTIN_FAIL, BuiltinFailParams {
							message: check.get("$returns").get("message").into(),
							..Default::default()
						}),
					},
				},
			},
			"wait" => all!(call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
				r#continue: check.get("$returns").get("result").into(),
				..Default::default()
			}), obj! {
				If(check.get("$returns").get("message").is_set()) => obj! {
					"$params" => obj! {
						"message" => check.get("$returns").get("message"),
					},
				},
			}),
		}.into(),
		..Default::default()
	}
	.publish()
}
