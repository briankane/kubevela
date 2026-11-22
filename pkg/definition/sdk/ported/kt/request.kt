// request, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val duration = def("Duration")
private val requestTimeout = def("RequestTimeout")
private val req = local("req")

/** request publishes request. */
fun request(): String = defineWorkflowStep(
	name = "request",
	imports = listOf("encoding/json", "vela/http", "vela/op"),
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
		"req" to call(HttpHTTPDo, HttpHTTPDoParams(
			method = p("method"),
			url = p("url"),
			request = cue("""{
	if params.body.value != _|_ {
		body: json.Marshal(params.body.value)
	}
	for f in ["header", "timeout", "headersFromSecret", "ratelimiter"] if params[f].value != _|_ {
		(f): params[f].value
	}
}"""),
		)),
		"wait" to all(cue("op.#ConditionalWait"), obj(
			"continue" to req["\$returns"].isSet(),
			"message" to cue("\"Waiting for response from \\(params.url.value)\""),
		)),
		"fail" to all(cue("op.#Steps"), obj(
			If(cue("req.\$returns.statusCode >= 400")) to obj(
				"requestFail" to all(cue("op.#Fail"), obj(
					"message" to cue("\"request of \\(params.url.value) is fail: \\(req.\$returns.statusCode)\""),
				)),
			),
		)),
		If(req["\$returns"].isSet()) to obj(
			"responseBody" to req["\$returns"]["body"],
			If(cue("json.Valid(req.\$returns.body)")) to obj(
				"response" to cue("json.Unmarshal(req.\$returns.body)"),
			),
		),
	),
)
