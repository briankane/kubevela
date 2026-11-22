"""suspend, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinSuspend

p = param_refs()
ctx = context()

print(define_workflow_step(
	"suspend",
	imports=["vela/builtin"],
	description="Suspend the current workflow, it can be resumed by 'vela workflow resume' command.",
	category="Process Control",
	params=decl({
		"duration": string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
		"message": string().describe("The suspend message to show").optional(),
	}),
	run={
		"suspend": all_of(BuiltinSuspend, {
			"$params": {
				If(p.duration.is_set()): {
					"duration": p.duration,
				},
				If(p.message.is_set()): {
					"message": p.message,
				},
			},
		}),
	},
))
