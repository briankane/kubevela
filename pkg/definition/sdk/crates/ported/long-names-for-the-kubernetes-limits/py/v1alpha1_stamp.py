"""stamp, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

v1alpha1_stamp = define_trait(
	"stamp",
	description="A trait with a long installed name.",
	params=decl({
	}),
	appliesTo=[
		"*",
	],
	patch={
		"metadata": {
			"labels": {
				"stamped": "yes",
			},
		},
	},
)
