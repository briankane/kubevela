"""note, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_note = define_component(
	"note",
	description="",
	alias="",
	annotations={
		"resource.oam.dev/placement": "runtime",
	},
	params=decl({
		"message": param_of(one_of("v1", string_type)).default("v1"),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"note": p.message,
			},
		}),
	},
)
