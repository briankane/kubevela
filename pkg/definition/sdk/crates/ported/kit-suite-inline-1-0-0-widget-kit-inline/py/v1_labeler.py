"""labeler, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

v1_labeler = define_trait(
	"labeler",
	description="Adds widget-kit-inline labels to the component's workload.",
	alias="",
	params=decl({
		"tier": param_of(one_of("bronze", string_type)).describe("Value of the kitinline.example.com/tier label").default("bronze"),
	}),
	podDisruptive=False,
	patch={
		"metadata": {
			"labels": {
				"kitinline.example.com/tier": p.tier,
				"kitinline.example.com/labeled-by": "widget-kit-inline-v1-labeler",
			},
		},
	},
)
