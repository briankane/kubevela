"""request, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, string
from vela_definitions.define import (If, at, context, decl, def_, field, ge, int_type, key, list_type, local, map_type,
                                     marked, obj_for, object_type, only_if, param_of, param_refs, parameter_schema,
                                     spread, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.stdlib import json_
from vela_definitions.providers import HttpHTTPDo, OpConditionalWait, OpFail, OpSteps

p = param_refs()
ctx = context()
duration = def_("Duration")
requestTimeout = def_("RequestTimeout")
params = local("params")
req = HttpHTTPDo.result("req")

print(define_workflow_step(
	"request",
	imports=["vela/http", "vela/op"],
	helpers={
		# #Duration is a Go duration string, which the http provider bounds when the step runs.
		duration: string_type.matches("^(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+$"),
		requestTimeout: parameter_schema.with_({
			"type": duration,
			"description": "The timeout of this request (Go duration string, e.g. \"30s\", \"2m\", \"500ms\"). Defaults to 3s when omitted; must be greater than 0 and at most the controller's maximum, 60s by default. Invalid values fail when the step runs.",
		}),
	},
	description="Send request to the url",
	alias="",
	params=decl({
		"url": string(),
		"method": enum("GET", "POST", "PUT", "DELETE").default("GET"),
		"body": param_of(object_type).optional(),
		"header": param_of(map_type(string_type)).optional(),
		"timeout": requestTimeout,
		"headersFromSecret": param_of(list_type({
	"header": marked(string_type).usage("The HTTP header name to set"),
	"secret": marked(string_type).usage("The name of the Kubernetes Secret"),
	"key": marked(string_type).usage("The key within Secret.Data whose value becomes the header value"),
})).describe("Headers whose values are sourced from Kubernetes Secrets in the Application's namespace").optional(),
		"ratelimiter": param_of({
	"limit": marked(int_type.above(0)).usage("The maximum number of requests allowed within the period. Must be greater than 0."),
	"period": marked(string_type.matches("^(0|(([0-9]+(\\.[0-9]*)?|\\.[0-9]+)(ns|us|µs|μs|ms|s|m|h))+)$")).usage("The time window for rate limiting (Go duration string, e.g. \"1s\", \"100ms\")."),
}).describe("The rate limiter of the request").optional(),
	}),
	attributes={},
	category="External Integration",
	idempotent=False,
	run={
		"req": HttpHTTPDo.call_with({
			"method": p.method,
			"url": p.url,
			"request": {
				If(p.body.is_set()): {
					"body": json_.marshal(p.body),
				},
				**spread(obj_for([
					"header",
					"timeout",
					"headersFromSecret",
					"ratelimiter",
				], lambda item: only_if(field(at(params, item), "value").is_set(), {
						key(item): field(at(params, item), "value"),
					}))),
			},
		}),
		"wait": OpConditionalWait.with_({
			"continue": req.returns().is_set(),
			"message": fmt("Waiting for response from {}", p.url),
		}),
		"fail": OpSteps.with_({
			If(ge(req.returns().statusCode, 400)): {
				"requestFail": OpFail.with_({
					"message": fmt("request of {} is fail: {}", p.url, req.returns().statusCode),
				}),
			},
		}),
		If(req.returns().is_set()): {
			"responseBody": req.returns().body,
			If(json_.valid(req.returns().body)): {
				"response": json_.unmarshal(req.returns().body),
			},
		},
	},
))
