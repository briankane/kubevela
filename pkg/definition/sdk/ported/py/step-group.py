"""step-group, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_workflow_step

p = param_refs()
ctx = context()

print(define_workflow_step(
	"step-group",
	description="A special step that you can declare 'subSteps' in it, 'subSteps' is an array containing any step type whose valid parameters do not include the `step-group` step type itself. The sub steps were executed in parallel.",
	category="Process Control",
	params=decl({
	}),
	# The engine runs the sub steps; nop keeps the template from being empty, which is invalid.
	run={
		"nop": {},
	},
))
