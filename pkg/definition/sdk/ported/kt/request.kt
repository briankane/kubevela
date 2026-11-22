// request, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** request publishes request. */
fun request(): String = define(
	kind = "workflow-step",
	name = "request",
	imports = listOf("encoding/json", "vela/http", "vela/op"),
	helpers = obj(
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		"#Duration" to cue("string & =~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$\""),
		"#RequestTimeout" to all(cue("definition.#Parameter"), obj(
			"type" to cue("#Duration"),
			"description" to "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		)),
	),
	spec = obj(
		"description" to "Send request to the url",
		"alias" to "",
		"attributes" to obj(),
		"category" to "External Integration",
		"params" to decl(obj(
			"url" to t.string(),
			"method" to t.enum("GET", "POST", "PUT", "DELETE").default("GET"),
			"body" to t.cue("{...}").optional(),
			"header" to t.cue("""{
	[string]: string
}""").optional(),
			"timeout" to rawParam("#RequestTimeout"),
			"headersFromSecret" to t.cue("""[...{
	// +usage=The HTTP header name to set
	header: string
	// +usage=The name of the Kubernetes Secret
	secret: string
	// +usage=The key within Secret.Data whose value becomes the header value
	key: string
}]""").describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
			"ratelimiter" to t.cue("{\n\t// +usage=The maximum number of requests allowed within the period. Must be greater than 0.\n\tlimit: int & >0\n\t// +usage=The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\").\n\tperiod: string & =~\"^(0|(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)\$\"\n}").describe("The rate limiter of the request").optional(),
		)),
		"run" to obj(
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
				"continue" to cue("req.\$returns").isSet(),
				"message" to cue("\"Waiting for response from \\(params.url.value)\""),
			)),
			"fail" to all(cue("op.#Steps"), obj(
				If(cue("req.\$returns.statusCode >= 400")) to obj(
					"requestFail" to all(cue("op.#Fail"), obj(
						"message" to cue("\"request of \\(params.url.value) is fail: \\(req.\$returns.statusCode)\""),
					)),
				),
			)),
			If(cue("req.\$returns").isSet()) to obj(
				"responseBody" to cue("req.\$returns.body"),
				If(cue("json.Valid(req.\$returns.body)")) to obj(
					"response" to cue("json.Unmarshal(req.\$returns.body)"),
				),
			),
		),
	),
)
