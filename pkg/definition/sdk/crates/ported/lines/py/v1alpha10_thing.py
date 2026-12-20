"""thing, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1alpha10_thing = define_component(
	"thing",
	description="The v1alpha10 thing.",
	params=decl({
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"line": "v1alpha10",
			},
		}),
	},
)
