// request, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val duration = def("Duration")
private val requestTimeout = def("RequestTimeout")
private val params = local("params")
private val req = HttpHTTPDo.result("req")

/** request publishes request. */
fun request(): String = defineWorkflowStep(
	name = "request",
	imports = listOf("vela/http", "vela/op"),
	helpers = obj(
		// #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration to stringType.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+\$"),
		requestTimeout to parameterSchema.with(obj(
			"type" to duration,
			"description" to "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		)),
	),
	description = "Send request to the url",
	alias = "",
	params = decl(obj(
		"url" to t.string(),
		"method" to t.enum("GET", "POST", "PUT", "DELETE").default("GET"),
		"body" to paramOf(objectType).optional(),
		"header" to paramOf(mapType(stringType)).optional(),
		"timeout" to requestTimeout,
		"headersFromSecret" to paramOf(listType(obj(
			"header" to marked(stringType).usage("The HTTP header name to set"),
			"secret" to marked(stringType).usage("The name of the Kubernetes Secret"),
			"key" to marked(stringType).usage("The key within Secret.Data whose value becomes the header value"),
		))).describe("Headers whose values are sourced from Kubernetes Secrets in the Application's namespace").optional(),
		"ratelimiter" to paramOf(obj(
			"limit" to marked(intType.above(0)).usage("The maximum number of requests allowed within the period. Must be greater than 0."),
			"period" to marked(stringType.matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)\$")).usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
		)).describe("The rate limiter of the request").optional(),
	)),
	attributes = obj(),
	category = "External Integration",
	idempotent = false,
	run = obj(
		"req" to HttpHTTPDo.callWith(obj(
			"method" to p("method"),
			"url" to p("url"),
			"request" to obj(
				If(p("body").isSet()) to obj(
					"body" to json.marshal(p("body")),
				),
				spread(objFor(arr(
					"header",
					"timeout",
					"headersFromSecret",
					"ratelimiter",
				), { item -> onlyIf(field(at(params, item), "value").isSet(), obj(
						key(item) to field(at(params, item), "value"),
					)) })),
			),
		)),
		"wait" to OpConditionalWait.with(obj(
			"continue" to req.returns().ref.isSet(),
			"message" to fmt("Waiting for response from {}", p("url")),
		)),
		"fail" to OpSteps.with(obj(
			If(ge(req.returns().statusCode, 400)) to obj(
				"requestFail" to OpFail.with(obj(
					"message" to fmt("request of {} is fail: {}", p("url"), req.returns().statusCode),
				)),
			),
		)),
		If(req.returns().ref.isSet()) to obj(
			"responseBody" to req.returns().body,
			If(json.valid(req.returns().body)) to obj(
				"response" to json.unmarshal(req.returns().body),
			),
		),
	),
)
