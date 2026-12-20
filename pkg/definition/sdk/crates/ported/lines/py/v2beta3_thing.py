"""thing, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v2beta3_thing = define_component(
	"thing",
	description="The v2beta3 thing.",
	params=decl({
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"line": "v2beta3",
			},
		}),
	},
)
