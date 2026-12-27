// request, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// request publishes request.
pub fn request() -> String {
	let duration = def("Duration");
	let requestTimeout = def("RequestTimeout");
	let params = local("params");
	let req = HTTP_HTTP_DO.result("req");
	WorkflowStepDefinition {
		name: "request",
		imports: vec!["vela/http", "vela/op"],
		helpers: Some(obj! {
			// #Duration is a Go duration string, which the http provider bounds when the step runs.
			duration => string_type().matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
			requestTimeout => parameter_schema().with(obj! {
				"type" => duration.clone(),
				"description" => "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
			}),
		}.into_value()),
		description: "Send request to the url".into(),
		alias: "".into(),
		params: decl(obj! {
			"url" => t::string(),
			"method" => t::one_of(&["GET", "POST", "PUT", "DELETE"]).default("GET"),
			"body" => param_of(object_type()).optional(),
			"header" => param_of(map_type(string_type())).optional(),
			"timeout" => requestTimeout.clone(),
			"headersFromSecret" => param_of(list_type(obj! {
			"header" => marked(string_type()).usage("The HTTP header name to set"),
			"secret" => marked(string_type()).usage("The name of the Kubernetes Secret"),
			"key" => marked(string_type()).usage("The key within Secret.Data whose value becomes the header value"),
		})).describe("Headers whose values are sourced from Kubernetes Secrets in the Application's namespace").optional(),
			"ratelimiter" => param_of(obj! {
			"limit" => marked(int_type().above(0)).usage("The maximum number of requests allowed within the period. Must be greater than 0."),
			"period" => marked(string_type().matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$")).usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
		}).describe("The rate limiter of the request").optional(),
		}).into(),
		attributes: obj! {}.into(),
		category: "External Integration".into(),
		idempotent: false.into(),
		run: obj! {
			"req" => HTTP_HTTP_DO.call_with(obj! {
				"method" => p("method"),
				"url" => p("url"),
				"request" => obj! {
					If(p("body").is_set()) => obj! {
						"body" => json::marshal(p("body")),
					},
					..obj_for(arr![
						"header",
						"timeout",
						"headersFromSecret",
						"ratelimiter",
					], |item| only_if(field!(at(params.clone(), item.clone()), "value").is_set(), obj! {
							key(item.clone()) => field!(at(params.clone(), item.clone()), "value"),
						})),
				},
			}),
			"wait" => OP_CONDITIONAL_WAIT.with(obj! {
				"continue" => req.returns().0.clone().is_set(),
				"message" => fmt!("Waiting for response from {}", p("url")),
			}),
			"fail" => OP_STEPS.with(obj! {
				If(ge(req.returns().status_code(), 400)) => obj! {
					"requestFail" => OP_FAIL.with(obj! {
						"message" => fmt!("request of {} is fail: {}", p("url"), req.returns().status_code()),
					}),
				},
			}),
			If(req.returns().0.clone().is_set()) => obj! {
				"responseBody" => req.returns().body(),
				If(json::valid(req.returns().body())) => obj! {
					"response" => json::unmarshal(req.returns().body()),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
