// step-group, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*

/** stepGroup publishes step-group. */
fun stepGroup(): String = defineWorkflowStep(
	name = "step-group",
	description = "A special step that you can declare 'subSteps' in it, 'subSteps' is an array containing any step type whose valid parameters do not include the `step-group` step type itself. The sub steps were executed in parallel.",
	params = decl(obj(
	)),
	category = "Process Control",
	idempotent = true,
	// The engine runs the sub steps; nop keeps the template from being empty, which is invalid.
	run = obj(
		"nop" to obj(),
	),
)
