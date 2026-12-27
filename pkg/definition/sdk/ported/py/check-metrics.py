"""check-metrics, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (If, all_of, call, context, decl, eq, local, or_else, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinConditionalWait, BuiltinConditionalWaitParams, BuiltinFail, BuiltinFailParams, MetricsPromCheck, MetricsPromCheckParams

p = param_refs()
ctx = context()
check = MetricsPromCheck.result("check")

print(define_workflow_step(
	"check-metrics",
	imports=["vela/builtin", "vela/metrics"],
	description="Verify application's metrics",
	labels={
		"catalog": "Delivery",
	},
	params=decl({
		"query": string().describe("Query is a raw prometheus query to perform"),
		"metricEndpoint": string().describe("The HTTP address and port of the prometheus server").default("http://prometheus-server.o11y-system.svc:9090").optional(),
		"condition": string().describe("Condition is an expression which determines if a measurement is considered successful. eg: \u003e=0.95"),
		"duration": string().describe("Duration defines the duration of time required for this step to be considered successful.").default("5m").optional(),
		"failDuration": string().describe("FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed.").default("2m").optional(),
	}),
	category="Application Delivery",
	idempotent=True,
	run={
		"check": call(MetricsPromCheck, MetricsPromCheckParams(
			query=p.query,
			metricEndpoint=or_else(p.metricEndpoint, "http://prometheus-server.o11y-system.svc:9090"),
			condition=p.condition,
			failDuration=or_else(p.failDuration, "2m"),
			duration=or_else(p.duration, "5m"),
		)),
		"fail": {
			If(check.returns().failed.is_set()): {
				If(eq(check.returns().failed, True)): {
					"breakWorkflow": call(BuiltinFail, BuiltinFailParams(
						message=check.returns().message,
					)),
				},
			},
		},
		"wait": all_of(call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
			continue_=check.returns().result,
		)), {
			If(check.returns().message.is_set()): {
				"$params": {
					"message": check.returns().message,
				},
			},
		}),
	},
))
