"""labeler, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

v2_labeler = define_trait(
	"labeler",
	description="widget-kit v2 labeler: tier label plus a line label.",
	params=decl({
		"tier": param_of(one_of("silver", string_type)).default("silver"),
	}),
	podDisruptive=False,
	patch={
		"metadata": {
			"labels": {
				"kit.example.com/tier": p.tier,
				"kit.example.com/line": "v2",
				"kit.example.com/labeled-by": "widget-kit-v2-labeler",
			},
		},
	},
)
