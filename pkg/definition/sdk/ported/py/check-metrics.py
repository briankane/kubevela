"""check-metrics, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, BuiltinFail, BuiltinFailParams, MetricsPromCheck, MetricsPromCheckParams

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"check-metrics",
	{
		"description": "Verify application's metrics",
		"category": "Application Delivery",
		"labels": {
			"catalog": "Delivery",
		},
		"params": decl({
			"query": string().describe("Query is a raw prometheus query to perform"),
			"metricEndpoint": string().describe("The HTTP address and port of the prometheus server").default("http://prometheus-server.o11y-system.svc:9090").optional(),
			"condition": string().describe("Condition is an expression which determines if a measurement is considered successful. eg: \u003e=0.95"),
			"duration": string().describe("Duration defines the duration of time required for this step to be considered successful.").default("5m").optional(),
			"failDuration": string().describe("FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed.").default("2m").optional(),
		}),
		"run": {
			"check": call(MetricsPromCheck, MetricsPromCheckParams(
				query=p.query,
				metricEndpoint=cue("[if params.metricEndpoint.value != _|_ {params.metricEndpoint.value}, \"http://prometheus-server.o11y-system.svc:9090\"][0]"),
				condition=p.condition,
				duration=cue("[if params.duration.value != _|_ {params.duration.value}, \"5m\"][0]"),
				failDuration=cue("[if params.failDuration.value != _|_ {params.failDuration.value}, \"2m\"][0]"),
			)),
			"fail": {
				If(cue("check.$returns.failed").is_set()): {
					If(eq(cue("check.$returns.failed"), True)): {
						"breakWorkflow": call(BuiltinFail, BuiltinFailParams(
							message=cue("check.$returns.message"),
						)),
					},
				},
			},
			"wait": all_of(call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
				continue_=cue("check.$returns.result"),
			)), {
				If(cue("check.$returns.message").is_set()): {
					"$params": {
						"message": cue("check.$returns.message"),
					},
				},
			}),
		},
	},
	imports=["vela/builtin", "vela/metrics"],
))
