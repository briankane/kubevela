// check-metrics, generated from its CUE by structured.GenerateSDK.
import { all, call, context, decl, eq, If, local, orElse, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin, metrics } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const check = metrics.PromCheck.result("check");

console.log(defineWorkflowStep({
	name: "check-metrics",
	imports: ["vela/builtin", "vela/metrics"],
	description: "Verify application's metrics",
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
	category: "Application Delivery",
	idempotent: true,
	run: {
		check: call(metrics.PromCheck, {
			query: p.query,
			metricEndpoint: orElse(p.metricEndpoint, "http://prometheus-server.o11y-system.svc:9090"),
			condition: p.condition,
			failDuration: orElse(p.failDuration, "2m"),
			duration: orElse(p.duration, "5m"),
		}),
		fail: {
			[If(check.returns().failed.isSet())]: {
				[If(eq(check.returns().failed, true))]: {
					breakWorkflow: call(builtin.Fail, {
						message: check.returns().message,
					}),
				},
			},
		},
		wait: all(call(builtin.ConditionalWait, {
			continue: check.returns().result,
		}), {
			[If(check.returns().message.isSet())]: {
				$params: {
					message: check.returns().message,
				},
			},
		}),
	},
}));
