import (
	"vela/definition"
	"vela/metrics"
	"vela/builtin"
)

"check-metrics": definition.#WorkflowStep & {
	description: "Verify application's metrics"
	category:    "Application Delivery"
	labels: catalog: "Delivery"
	params: {
		query: {type: string, required: true, description: "Query is a raw prometheus query to perform"}
		metricEndpoint: {type: string, default: "http://prometheus-server.o11y-system.svc:9090", description: "The HTTP address and port of the prometheus server"}
		condition: {type: string, required: true, description: "Condition is an expression which determines if a measurement is considered successful. eg: >=0.95"}
		duration: {type: string, default: "5m", description: "Duration defines the duration of time required for this step to be considered successful."}
		failDuration: {type: string, default: "2m", description: "FailDuration is the duration of time that, if the check fails, will result in the step being marked as failed."}
	}
	run: {
		check: metrics.#PromCheck & {
			$params: {
				query:          params.query.value
				metricEndpoint: params.metricEndpoint.value
				condition:      params.condition.value
				duration:       params.duration.value
				failDuration:   params.failDuration.value
			}
		}

		fail: {
			if check.$returns.failed != _|_ {
				if check.$returns.failed == true {
					breakWorkflow: builtin.#Fail & {
						$params: message: check.$returns.message
					}
				}
			}
		}

		wait: builtin.#ConditionalWait & {
			$params: continue: check.$returns.result
			if check.$returns.message != _|_ {
				$params: message: check.$returns.message
			}
		}
	}
}
