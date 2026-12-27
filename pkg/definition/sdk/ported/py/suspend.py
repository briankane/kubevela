"""suspend, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (If, context, decl, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinSuspend

p = param_refs()
ctx = context()

print(define_workflow_step(
	"suspend",
	imports=["vela/builtin"],
	description="Suspend the current workflow, it can be resumed by 'vela workflow resume' command.",
	params=decl({
		"duration": string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
		"message": string().describe("The suspend message to show").optional(),
	}),
	category="Process Control",
	idempotent=True,
	run={
		"suspend": BuiltinSuspend.call_with({
			If(p.duration.is_set()): {
				"duration": p.duration,
			},
			If(p.message.is_set()): {
				"message": p.message,
			},
		}),
	},
))
