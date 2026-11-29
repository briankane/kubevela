"""probe, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_probe = define_component(
	"probe",
	description="probe-kit v1 probe (build b).",
	params=decl({
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"build": "b",
			},
		}),
	},
)
