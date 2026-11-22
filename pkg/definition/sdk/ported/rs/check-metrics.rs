// check-metrics, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// check_metrics publishes check-metrics.
pub fn check_metrics() -> String {
	Def {
		kind: "workflow-step",
		name: "check-metrics",
		imports: vec!["vela/builtin", "vela/metrics"],
		spec: obj! {
			"description" => "Verify application's metrics",
			"category" => "Application Delivery",
			"labels" => obj! {
				"catalog" => "Delivery",
			},
			"params" => decl(obj! {
				"query" => t::string().describe("Query is a raw prometheus query to perform"),
				"metricEndpoint" => t::string().describe("The HTTP address and port of the prometheus server").default("http://prometheus-server.o11y-system.svc:9090").optional(),
				"condition" => t::string().describe("Condition is an expression which determines if a measurement is considered successful. eg: >=0.95"),
				"duration" => t::string().describe("Duration defines the duration of time required for this step to be considered successful.").default("5m").optional(),
				"failDuration" => t::string().describe("FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed.").default("2m").optional(),
			}),
			"run" => obj! {
				"check" => call(METRICS_PROM_CHECK, MetricsPromCheckParams {
					query: p("query").into(),
					metric_endpoint: cue("[if params.metricEndpoint.value != _|_ {params.metricEndpoint.value}, \"http://prometheus-server.o11y-system.svc:9090\"][0]").into(),
					condition: p("condition").into(),
					duration: cue("[if params.duration.value != _|_ {params.duration.value}, \"5m\"][0]").into(),
					fail_duration: cue("[if params.failDuration.value != _|_ {params.failDuration.value}, \"2m\"][0]").into(),
					..Default::default()
				}),
				"fail" => obj! {
					If(cue("check.$returns.failed").is_set()) => obj! {
						If(eq(cue("check.$returns.failed"), true)) => obj! {
							"breakWorkflow" => call(BUILTIN_FAIL, BuiltinFailParams {
								message: cue("check.$returns.message").into(),
								..Default::default()
							}),
						},
					},
				},
				"wait" => all!(call(BUILTIN_CONDITIONAL_WAIT, BuiltinConditionalWaitParams {
					r#continue: cue("check.$returns.result").into(),
					..Default::default()
				}), obj! {
					If(cue("check.$returns.message").is_set()) => obj! {
						"$params" => obj! {
							"message" => cue("check.$returns.message"),
						},
					},
				}),
			},
		},
		..Default::default()
	}
	.publish()
}
