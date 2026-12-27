import "vela/test"

"asks for what it is given, with the defaults": test.#WorkflowStepExec & {
	definition: "dispatch-operations"
	parameter: {
		selector: componentType: "postgres"
		template: "backup"
		parameters: days: 3
	}
	mocks: "vela/operation": "#Dispatch": $returns: {succeeded: 1, failed: 0, children: []}
	expect: {
		phase: "succeeded"
		calls: "vela/operation": "#Dispatch": [{$params: {
			selector: componentType: "postgres"
			template:       "backup"
			onChildFailure: "continue"
			onMissing:      "Skip"
			parameters: days: 3
		}}]
	}
}

"passes a threshold, a cluster and the names to inherit through": test.#WorkflowStepExec & {
	definition: "dispatch-operations"
	parameter: {
		selector: matchLabels: role: "replica"
		template: "promote"
		cluster:  "eu-west"
		inheritParameters: ["region"]
		onChildFailure: threshold: 2
		onMissing: "Fail"
		retention: {ttlSecondsAfterFinished: 60, onFailure: "Retain"}
	}
	mocks: "vela/operation": "#Dispatch": $returns: {succeeded: 2, failed: 0, children: []}
	expect: calls: "vela/operation": "#Dispatch": [{$params: {
		selector: matchLabels: role: "replica"
		cluster: "eu-west"
		inheritParameters: ["region"]
		onChildFailure: threshold: 2
		onMissing: "Fail"
		retention: {ttlSecondsAfterFinished: 60, onFailure: "Retain"}
	}}]
}

"an unknown policy is refused": test.#WorkflowStepExec & {
	definition: "dispatch-operations"
	parameter: {selector: componentType: "postgres", template: "backup", onChildFailure: "ignore"}
	expect: phase: "failed"
}

"a template is required": test.#WorkflowStepExec & {
	definition: "dispatch-operations"
	parameter: selector: componentType: "postgres"
	expect: phase: "failed"
}
