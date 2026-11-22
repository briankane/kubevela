// request, generated from its CUE by structured.GenerateSDK.
use vela_definitions::*;
use vela_definitions::providers::*;

/// request publishes request.
pub fn request() -> String {
	let duration = def("Duration");
	let requestTimeout = def("RequestTimeout");
	let f = local("f");
	let params = local("params");
	let req = local("req");
	WorkflowStepDefinition {
		name: "request",
		imports: vec!["vela/http", "vela/op"],
		helpers: Some(obj! {
			// #Duration is a Go duration string, which the http provider bounds when the step runs.
			duration => string_type().matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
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
			"body" => param_of(object_type()).optional(),
			"header" => param_of(map_type(string_type())).optional(),
			"timeout" => requestTimeout.clone(),
			"headersFromSecret" => param_of(list_type(obj! {
			Doc("header") => usage("The HTTP header name to set"),
			"header" => string_type(),
			Doc("secret") => usage("The name of the Kubernetes Secret"),
			"secret" => string_type(),
			Doc("key") => usage("The key within Secret.Data whose value becomes the header value"),
			"key" => string_type(),
		})).describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
			"ratelimiter" => param_of(obj! {
			Doc("limit") => usage("The maximum number of requests allowed within the period. Must be greater than 0."),
			"limit" => int_type().above(0),
			Doc("period") => usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
			"period" => string_type().matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$"),
		}).describe("The rate limiter of the request").optional(),
		}).into(),
		run: obj! {
			"req" => all!(HTTP_HTTP_DO, obj! {
				"$params" => obj! {
					"method" => p("method"),
					"url" => p("url"),
					"request" => obj! {
						If(p("body").is_set()) => obj! {
							"body" => json::marshal(p("body")),
						},
						clauses!(For("f", arr![
							"header",
							"timeout",
							"headersFromSecret",
							"ratelimiter",
						]), If(field!(at(params.clone(), f.clone()), "value").is_set())) => obj! {
							key(f.clone()) => field!(at(params.clone(), f.clone()), "value"),
						},
					},
				},
			}),
			"wait" => all!(OP_CONDITIONAL_WAIT, obj! {
				"continue" => req.get("$returns").is_set(),
				"message" => fmt!("Waiting for response from {}", p("url")),
			}),
			"fail" => all!(cue("op.#Steps"), obj! {
				If(ge(req.get("$returns").get("statusCode"), 400)) => obj! {
					"requestFail" => all!(OP_FAIL, obj! {
						"message" => fmt!("request of {} is fail: {}", p("url"), req.get("$returns").get("statusCode")),
					}),
				},
			}),
			If(req.get("$returns").is_set()) => obj! {
				"responseBody" => req.get("$returns").get("body"),
				If(json::valid(req.get("$returns").get("body"))) => obj! {
					"response" => json::unmarshal(req.get("$returns").get("body")),
				},
			},
		}.into(),
		..Default::default()
	}
	.publish()
}
