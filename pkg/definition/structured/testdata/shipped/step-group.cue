import "vela/definition"

"step-group": definition.#WorkflowStep & {
	idempotent: true
	description: "A special step that you can declare 'subSteps' in it, 'subSteps' is an array containing any step type whose valid parameters do not include the `step-group` step type itself. The sub steps were executed in parallel."
	category:    "Process Control"
	params: {}
	// The engine runs the sub steps; nop keeps the template from being empty, which is invalid.
	run: nop: {}
}
