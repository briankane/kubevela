// request, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val duration = def("Duration")
private val requestTimeout = def("RequestTimeout")
private val f = local("f")
private val params = local("params")
private val req = local("req")

/** request publishes request. */
fun request(): String = defineWorkflowStep(
	name = "request",
	imports = listOf("vela/http", "vela/op"),
	helpers = obj(
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration to stringType.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$"),
		requestTimeout to all(parameterSchema, obj(
			"type" to duration,
			"description" to "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		)),
	),
	description = "Send request to the url",
	alias = "",
	attributes = obj(),
	category = "External Integration",
	params = decl(obj(
		"url" to t.string(),
		"method" to t.enum("GET", "POST", "PUT", "DELETE").default("GET"),
		"body" to paramOf(objectType).optional(),
		"header" to paramOf(mapType(stringType)).optional(),
		"timeout" to requestTimeout,
		"headersFromSecret" to paramOf(listType(obj(
			Doc("header") to usage("The HTTP header name to set"),
			"header" to stringType,
			Doc("secret") to usage("The name of the Kubernetes Secret"),
			"secret" to stringType,
			Doc("key") to usage("The key within Secret.Data whose value becomes the header value"),
			"key" to stringType,
		))).describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
		"ratelimiter" to paramOf(obj(
			Doc("limit") to usage("The maximum number of requests allowed within the period. Must be greater than 0."),
			"limit" to intType.above(0),
			Doc("period") to usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
			"period" to stringType.matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)\$"),
		)).describe("The rate limiter of the request").optional(),
	)),
	run = obj(
		"req" to all(HttpHTTPDo, obj(
			"\$params" to obj(
				"method" to p("method"),
				"url" to p("url"),
				"request" to obj(
					If(p("body").isSet()) to obj(
						"body" to json.marshal(p("body")),
					),
					clauses(For("f", arr(
						"header",
						"timeout",
						"headersFromSecret",
						"ratelimiter",
					)), If(field(at(params, f), "value").isSet())) to obj(
						key(f) to field(at(params, f), "value"),
					),
				),
			),
		)),
		"wait" to all(OpConditionalWait, obj(
			"continue" to req["\$returns"].isSet(),
			"message" to fmt("Waiting for response from {}", p("url")),
		)),
		"fail" to all(cue("op.#Steps"), obj(
			If(ge(req["\$returns"]["statusCode"], 400)) to obj(
				"requestFail" to all(OpFail, obj(
					"message" to fmt("request of {} is fail: {}", p("url"), req["\$returns"]["statusCode"]),
				)),
			),
		)),
		If(req["\$returns"].isSet()) to obj(
			"responseBody" to req["\$returns"]["body"],
			If(json.valid(req["\$returns"]["body"])) to obj(
				"response" to json.unmarshal(req["\$returns"]["body"]),
			),
		),
	),
)
