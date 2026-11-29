"""note, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v2_note = define_component(
	"note",
	description="Placement e2e component.",
	params=decl({
		"message": param_of(one_of("v2", string_type)).default("v2"),
	}),
	workload={
		"definition": config_map({}),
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
