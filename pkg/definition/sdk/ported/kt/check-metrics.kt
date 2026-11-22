// check-metrics, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.providers.*

/** checkMetrics publishes check-metrics. */
fun checkMetrics(): String = define(
	kind = "workflow-step",
	name = "check-metrics",
	imports = listOf("vela/builtin", "vela/metrics"),
	spec = obj(
		"description" to "Verify application's metrics",
		"category" to "Application Delivery",
		"labels" to obj(
			"catalog" to "Delivery",
		),
		"params" to decl(obj(
			"query" to t.string().describe("Query is a raw prometheus query to perform"),
			"metricEndpoint" to t.string().describe("The HTTP address and port of the prometheus server").default("http://prometheus-server.o11y-system.svc:9090").optional(),
			"condition" to t.string().describe("Condition is an expression which determines if a measurement is considered successful. eg: >=0.95"),
			"duration" to t.string().describe("Duration defines the duration of time required for this step to be considered successful.").default("5m").optional(),
			"failDuration" to t.string().describe("FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed.").default("2m").optional(),
		)),
		"run" to obj(
			"check" to call(MetricsPromCheck, MetricsPromCheckParams(
				query = p("query"),
				metricEndpoint = cue("[if params.metricEndpoint.value != _|_ {params.metricEndpoint.value}, \"http://prometheus-server.o11y-system.svc:9090\"][0]"),
				condition = p("condition"),
				duration = cue("[if params.duration.value != _|_ {params.duration.value}, \"5m\"][0]"),
				failDuration = cue("[if params.failDuration.value != _|_ {params.failDuration.value}, \"2m\"][0]"),
			)),
			"fail" to obj(
				If(cue("check.\$returns.failed").isSet()) to obj(
					If(eq(cue("check.\$returns.failed"), true)) to obj(
						"breakWorkflow" to call(BuiltinFail, BuiltinFailParams(
							message = cue("check.\$returns.message"),
						)),
					),
				),
			),
			"wait" to all(call(BuiltinConditionalWait, BuiltinConditionalWaitParams(
				`continue` = cue("check.\$returns.result"),
			)), obj(
				If(cue("check.\$returns.message").isSet()) to obj(
					"\$params" to obj(
						"message" to cue("check.\$returns.message"),
					),
				),
			)),
		),
	),
)
