"""print-message-in-status, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import string
from vela_definitions.define import (call, context, decl, param_refs)
from vela_definitions.roles import define_workflow_step
from vela_definitions.providers import BuiltinMessage, BuiltinMessageParams

p = param_refs()
ctx = context()

print(define_workflow_step(
	"print-message-in-status",
	imports=["vela/builtin"],
	description="print message in workflow step status",
	params=decl({
		"message": string(),
	}),
	category="Process Control",
	idempotent=True,
	run={
		"msg": call(BuiltinMessage, BuiltinMessageParams(
			message=p.message,
		)),
	},
))
