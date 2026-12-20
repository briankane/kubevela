"""note, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_note = define_component(
	"note",
	description="A note.",
	params=decl({
		"text": param_of(one_of("$HOME", string_type)).default("$HOME"),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"text": p.text,
			},
		}),
	},
)
