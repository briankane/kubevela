// check-metrics, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

private val check = MetricsPromCheck.result("check")

/** checkMetrics publishes check-metrics. */
fun checkMetrics(): String = defineWorkflowStep(
	name = "check-metrics",
	imports = listOf("vela/builtin", "vela/metrics"),
	description = "Verify application's metrics",
	labels = obj(
		"catalog" to "Delivery",
	),
	params = decl(obj(
		"query" to t.string().describe("Query is a raw prometheus query to perform"),
		"metricEndpoint" to t.string().describe("The HTTP address and port of the prometheus server").default("http://prometheus-server.o11y-system.svc:9090").optional(),
		"condition" to t.string().describe("Condition is an expression which determines if a measurement is considered successful. eg: >=0.95"),
		"duration" to t.string().describe("Duration defines the duration of time required for this step to be considered successful.").default("5m").optional(),
		"failDuration" to t.string().describe("FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed.").default("2m").optional(),
	)),
	category = "Application Delivery",
	idempotent = true,
	run = obj(
		"check" to call(MetricsPromCheck, MetricsPromCheckParams(
			query = p("query"),
			metricEndpoint = As<String>(orElse(p("metricEndpoint"), "http://prometheus-server.o11y-system.svc:9090")),
			condition = p("condition"),
			failDuration = As<String>(orElse(p("failDuration"), "2m")),
			duration = As<String>(orElse(p("duration"), "5m")),
		)),
		"fail" to obj(
			If(check.returns().failed.isSet()) to obj(
				If(eq(check.returns().failed, true)) to obj(
					"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
						message = check.returns().message,
					)),
				),
			),
		),
		"wait" to all(call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
			`continue` = check.returns().result,
		)), obj(
			If(check.returns().message.isSet()) to obj(
				"\$params" to obj(
					"message" to check.returns().message,
				),
			),
		)),
	),
)
