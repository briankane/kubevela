// operation.cue
// Starts an Operation for each component it selects, and waits for them. In a step of an Operation only.
#Dispatch: {
	#provider: "operation"
	#do:       "dispatch"

	$params: {
		// Which components, by all that is given.
		selector: {
			componentType?: string
			matchLabels?: [string]: string
		}
		// The OperationTemplate each child runs, which the template of this Operation must name in a step.
		template: string
		// The cluster the children act on. The step's own, if left out.
		cluster?: string
		parameters?: {...}
		inheritParameters?: [...string]
		onChildFailure?: "continue" | "failFast" | {threshold: int & >=1}
		onMissing?:      "Fail" | "Skip"
		retention?: {...}
	}

	$returns?: {
		succeeded: int
		failed:    int
		children: [...{
			name:      string
			step:      string
			template:  string
			component: string
			cluster:   string
			phase?:    string
			message?:  string
		}]
	}
}
