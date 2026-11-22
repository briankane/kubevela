"""print-message-in-status, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)
from vela_definitions.providers import BuiltinMessage, BuiltinMessageParams

p = param_refs()
ctx = context()

print(define(
	"workflow-step",
	"print-message-in-status",
	{
		"description": "print message in workflow step status",
		"category": "Process Control",
		"params": decl({
			"message": string(),
		}),
		"run": {
			"msg": call(BuiltinMessage, BuiltinMessageParams(
				message=p.message,
			)),
		},
	},
	imports=["vela/builtin"],
))
