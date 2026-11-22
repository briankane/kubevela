// request, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// request publishes request.
pub fn request() -> String {
	let duration = def("Duration");
	let requestTimeout = def("RequestTimeout");
	let req = local("req");
	WorkflowStepDefinition {
		name: "request",
		imports: vec!["encoding/json", "vela/http", "vela/op"],
		helpers: Some(obj! {
			// #Duration is a Go duration string, which the http provider bounds when the step runs.
			duration => all!(string_type(), cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\"")),
			requestTimeout => all!(parameter_schema(), obj! {
				"type" => duration.clone(),
				"description" => "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
			}),
		}.into_value()),
		description: "Send request to the url".into(),
		alias: "".into(),
		attributes: obj! {}.into(),
		category: "External Integration".into(),
		params: decl(obj! {
			"url" => t::string(),
			"method" => t::one_of(&["GET", "POST", "PUT", "DELETE"]).default("GET"),
			"body" => t::cue("{...}").optional(),
			"header" => t::cue(r#"{
	[string]: string
}"#).optional(),
			"timeout" => raw_param("#RequestTimeout"),
			"headersFromSecret" => t::cue(r#"[...{
	// +usage=The HTTP header name to set
	header: string
	// +usage=The name of the Kubernetes Secret
	secret: string
	// +usage=The key within Secret.Data whose value becomes the header value
	key: string
}]"#).describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
			"ratelimiter" => t::cue(r#"{
	// +usage=The maximum number of requests allowed within the period. Must be greater than 0.
	limit: int & >0
	// +usage=The time window for rate limiting (Go duration string, e.g. "1s", "100ms").
	period: string & =~"^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$"
}"#).describe("The rate limiter of the request").optional(),
		}).into(),
		run: obj! {
			"req" => call(HTTP_HTTP_DO, HttpHTTPDoParams {
				method: p("method").into(),
				url: p("url").into(),
				request: cue(r#"{
	if params.body.value != _|_ {
		body: json.Marshal(params.body.value)
	}
	for f in ["header", "timeout", "headersFromSecret", "ratelimiter"] if params[f].value != _|_ {
		(f): params[f].value
	}
}"#).into(),
				..Default::default()
			}),
			"wait" => all!(cue("op.#ConditionalWait"), obj! {
				"continue" => req.get("$returns").is_set(),
				"message" => cue("\"Waiting for response from \\(params.url.value)\""),
			}),
			"fail" => all!(cue("op.#Steps"), obj! {
				If(cue("req.$returns.statusCode >= 400")) => obj! {
					"requestFail" => all!(cue("op.#Fail"), obj! {
						"message" => cue("\"request of \\(params.url.value) is fail: \\(req.$returns.statusCode)\""),
					}),
				},
			}),
			If(req.get("$returns").is_set()) => obj! {
				"responseBody" => req.get("$returns").get("body"),
				If(cue("json.Valid(req.$returns.body)")) => obj! {
					"response" => cue("json.Unmarshal(req.$returns.body)"),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
