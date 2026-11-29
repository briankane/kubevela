"""note, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_note = define_component(
	"note",
	description="",
	alias="",
	params=decl({
	}),
	workload={
		"definition": config_map({}),
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {},
		}),
	},
)
