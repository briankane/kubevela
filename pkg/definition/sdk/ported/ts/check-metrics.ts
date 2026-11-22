// check-metrics, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, orElse, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin, metrics } from "../../ts/providers";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "check-metrics",
	imports: ["vela/builtin", "vela/metrics"],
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
		check: call(metrics.PromCheck, {
			query: p.query,
			metricEndpoint: orElse(p.metricEndpoint, "http://prometheus-server.o11y-system.svc:9090"),
			condition: p.condition,
			duration: orElse(p.duration, "5m"),
			failDuration: orElse(p.failDuration, "2m"),
		}),
		fail: {
			[If(cue("check.$returns.failed").isSet())]: {
				[If(eq(cue("check.$returns.failed"), true))]: {
					breakWorkflow: call(builtin.Fail, {
						message: cue("check.$returns.message"),
					}),
				},
			},
		},
		wait: all(call(builtin.ConditionalWait, {
			continue: cue("check.$returns.result"),
		}), {
			[If(cue("check.$returns.message").isSet())]: {
				$params: {
					message: cue("check.$returns.message"),
				},
			},
		}),
	},
}));
