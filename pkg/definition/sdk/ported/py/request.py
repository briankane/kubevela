"""request, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, at, call, clauses, context, cue,
                                     decl, def_, each, eq, field, ge, int_type, key, list_type, local, map_type, ne,
                                     not_, object_type, or_, param_of, param_refs, parameter_schema, raw_param,
                                     string_type, usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import json_
from vela_definitions.providers import HttpHTTPDo, OpConditionalWait, OpFail

p = param_refs()
ctx = context()
duration = def_("Duration")
requestTimeout = def_("RequestTimeout")
f = local("f")
params = local("params")
req = local("req")

print(define_workflow_step(
	"request",
	imports=["vela/http", "vela/op"],
	helpers={
		# #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration: string_type.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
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
		"body": param_of(object_type).optional(),
		"header": param_of(map_type(string_type)).optional(),
		"timeout": requestTimeout,
		"headersFromSecret": param_of(list_type({
	Doc("header"): usage("The HTTP header name to set"),
	"header": string_type,
	Doc("secret"): usage("The name of the Kubernetes Secret"),
	"secret": string_type,
	Doc("key"): usage("The key within Secret.Data whose value becomes the header value"),
	"key": string_type,
})).describe("Headers whose values are sourced from Kubernetes Secrets").optional(),
		"ratelimiter": param_of({
	Doc("limit"): usage("The maximum number of requests allowed within the period. Must be greater than 0."),
	"limit": int_type.above(0),
	Doc("period"): usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
	"period": string_type.matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$"),
}).describe("The rate limiter of the request").optional(),
	}),
	run={
		"req": all_of(HttpHTTPDo, {
			"$params": {
				"method": p.method,
				"url": p.url,
				"request": {
					If(p.body.is_set()): {
						"body": json_.marshal(p.body),
					},
					clauses(For("f", [
						"header",
						"timeout",
						"headersFromSecret",
						"ratelimiter",
					]), If(field(at(params, f), "value").is_set())): {
						key(f): field(at(params, f), "value"),
					},
				},
			},
		}),
		"wait": all_of(OpConditionalWait, {
			"continue": req["$returns"].is_set(),
			"message": fmt("Waiting for response from {}", p.url),
		}),
		"fail": all_of(cue("op.#Steps"), {
			If(ge(req["$returns"].statusCode, 400)): {
				"requestFail": all_of(OpFail, {
					"message": fmt("request of {} is fail: {}", p.url, req["$returns"].statusCode),
				}),
			},
		}),
		If(req["$returns"].is_set()): {
			"responseBody": req["$returns"].body,
			If(json_.valid(req["$returns"].body)): {
				"response": json_.unmarshal(req["$returns"].body),
			},
		},
	},
))
