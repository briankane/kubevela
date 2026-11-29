"""when, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

v1_when = define_trait(
	"when",
	description="A trait named when.",
	params=decl({
		"return": param_of(one_of("r", string_type)).default("r"),
	}),
	appliesTo=[
		"*",
	],
	patch={
		"metadata": {
			"labels": {
				"keywords/when": p["return"],
			},
		},
	},
)
