// check-metrics, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "check-metrics",
	imports: ["vela/builtin", "vela/metrics"],
	spec: {
		description: "Verify application's metrics",
		category: "Application Delivery",
		labels: {
			catalog: "Delivery",
		},
		params: decl({
			"query": t.string().describe("Query is a raw prometheus query to perform"),
			"metricEndpoint": t.string().describe("The HTTP address and port of the prometheus server").default("http://prometheus-server.o11y-system.svc:9090").optional(),
			"condition": t.string().describe("Condition is an expression which determines if a measurement is considered successful. eg: \u003e=0.95"),
			"duration": t.string().describe("Duration defines the duration of time required for this step to be considered successful.").default("5m").optional(),
			"failDuration": t.string().describe("FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed.").default("2m").optional(),
		}),
		run: {
			check: all(cue("metrics.#PromCheck"), {
				$params: {
					query: p.query,
					metricEndpoint: cue("[if params.metricEndpoint.value != _|_ {params.metricEndpoint.value}, \"http://prometheus-server.o11y-system.svc:9090\"][0]"),
					condition: p.condition,
					duration: cue("[if params.duration.value != _|_ {params.duration.value}, \"5m\"][0]"),
					failDuration: cue("[if params.failDuration.value != _|_ {params.failDuration.value}, \"2m\"][0]"),
				},
			}),
			fail: {
				[If(cue("check.$returns.failed").isSet())]: {
					[If(eq(cue("check.$returns.failed"), true))]: {
						breakWorkflow: all(cue("builtin.#Fail"), {
							$params: {
								message: cue("check.$returns.message"),
							},
						}),
					},
				},
			},
			wait: all(cue("builtin.#ConditionalWait"), {
				$params: {
					continue: cue("check.$returns.result"),
				},
				[If(cue("check.$returns.message").isSet())]: {
					$params: {
						message: cue("check.$returns.message"),
					},
				},
			}),
		},
	},
}));
