"""flow-tag, decompiled by structured.DecompileCrate."""
from vela_definitions.core import string
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

v1_flow_tag = define_policy(
	"flow-tag",
	description="Labels the Application with who tagged it.",
	params=decl({
		"by": string().describe("Value of the flow.example.com/tagged-by label"),
	}),
	scope="Application",
	output={
		"labels": {
			"flow.example.com/tagged-by": p.by,
		},
	},
)
