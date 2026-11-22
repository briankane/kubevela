"""request, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, local, ne, not_, or_, param_refs, parameter_schema, raw_param,
                                     string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import HttpHTTPDo, HttpHTTPDoParams

p = param_refs()
ctx = context()
duration = def_("Duration")
requestTimeout = def_("RequestTimeout")
req = local("req")

print(define_workflow_step(
	"request",
	imports=["encoding/json", "vela/http", "vela/op"],
	helpers={
		# #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration: all_of(string_type, cue("=~\"^(([0-9]+(\\\\.[0-9]*)?|\\\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$\"")),
		requestTimeout: all_of(parameter_schema, {
			"type": duration,
			"description": "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
	},
	description="Send request to the url",
	alias="",
	attributes={},
	category="External Integration",
	params=decl({
		"url": string(),
		"method": enum("GET", "POST", "PUT", "DELETE").default("GET"),
		"body": cue_type("{...}").optional(),
		"header": cue_type(r'''{
	[string]: string
}''').optional(),
		"timeout": raw_param("#RequestTimeout"),
		"headersFromSecret": cue_type(r'''[...{
	// +usage=The HTTP header name to set
	header: string
	// +usage=The name of the Kubernetes Secret
	secret: string
	// +usage=The key within Secret.Data whose value becomes the header value
	key: string
}]''').describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
		"ratelimiter": cue_type(r'''{
	// +usage=The maximum number of requests allowed within the period. Must be greater than 0.
	limit: int & >0
	// +usage=The time window for rate limiting (Go duration string, e.g. "1s", "100ms").
	period: string & =~"^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$"
}''').describe("The rate limiter of the request").optional(),
	}),
	run={
		"req": call(HttpHTTPDo, HttpHTTPDoParams(
			method=p.method,
			url=p.url,
			request=cue(r'''{
	if params.body.value != _|_ {
		body: json.Marshal(params.body.value)
	}
	for f in ["header", "timeout", "headersFromSecret", "ratelimiter"] if params[f].value != _|_ {
		(f): params[f].value
	}
}'''),
		)),
		"wait": all_of(cue("op.#ConditionalWait"), {
			"continue": req["$returns"].is_set(),
			"message": cue("\"Waiting for response from \\(params.url.value)\""),
		}),
		"fail": all_of(cue("op.#Steps"), {
			If(cue("req.$returns.statusCode \u003e= 400")): {
				"requestFail": all_of(cue("op.#Fail"), {
					"message": cue("\"request of \\(params.url.value) is fail: \\(req.$returns.statusCode)\""),
				}),
			},
		}),
		If(req["$returns"].is_set()): {
			"responseBody": req["$returns"].body,
			If(cue("json.Valid(req.$returns.body)")): {
				"response": cue("json.Unmarshal(req.$returns.body)"),
			},
		},
	},
))
