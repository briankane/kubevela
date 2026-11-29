"""labeler, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

v1_labeler = define_trait(
	"labeler",
	description="Adds gadget-kit labels to the component's workload.",
	alias="",
	params=decl({
	}),
	podDisruptive=False,
	patch={
		"metadata": {
			"labels": {
				"kit.example.com/labeled-by": "gadget-kit-v1-labeler",
			},
		},
	},
)
