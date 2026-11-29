"""sized, decompiled by structured.DecompileCrate."""
from vela_definitions.core import fmt, integer
from vela_definitions.define import (context, decl, float_type, int_type, one_of, param_of, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_sized = define_component(
	"sized",
	description="Defaults past what a float holds.",
	params=decl({
		"big": param_of(one_of(9007199254740993, int_type)).default(9007199254740993),
		"neg": integer().default(-7),
		"frac": param_of(one_of(0.25, float_type)).default(0.25),
		"min": param_of(int_type.min(-9223372036854775808)),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"big": fmt("{}", p.big),
				"neg": fmt("{}", p.neg),
				"frac": fmt("{}", p.frac),
			},
		}),
	},
)
