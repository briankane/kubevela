"""check-metrics, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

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
			"check": cue(r'''metrics.#PromCheck & {
	$params: {
		query: params.query.value
		metricEndpoint: [if params.metricEndpoint.value != _|_ {params.metricEndpoint.value}, "http://prometheus-server.o11y-system.svc:9090"][0]
		condition: params.condition.value
		duration: [if params.duration.value != _|_ {params.duration.value}, "5m"][0]
		failDuration: [if params.failDuration.value != _|_ {params.failDuration.value}, "2m"][0]
	}
}'''),
			"fail": cue(r'''{
	if check.$returns.failed != _|_ {
		if check.$returns.failed == true {
			breakWorkflow: builtin.#Fail & {
				$params: message: check.$returns.message
			}
		}
	}
}'''),
			"wait": cue(r'''builtin.#ConditionalWait & {
	$params: continue: check.$returns.result
	if check.$returns.message != _|_ {
		$params: message: check.$returns.message
	}
}'''),
		},
	},
	imports=["vela/builtin", "vela/metrics"],
))
