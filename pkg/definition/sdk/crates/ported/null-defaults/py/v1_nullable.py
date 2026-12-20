"""nullable, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (If, NULL, context, decl, ne, object_type, one_of, param_of, param_refs,
                                     string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_nullable = define_component(
	"nullable",
	description="Parameters defaulting to null.",
	params=decl({
		"name": param_of(one_of(NULL, string_type)).default(NULL),
		"limits": param_of(one_of(NULL, object_type)).default(NULL),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			If(ne(p.name, NULL)): {
				"data": {
					"name": p.name,
				},
			},
		}),
	},
)
