"""gauge, decompiled by structured.DecompileCrate."""
from vela_definitions.core import fmt
from vela_definitions.define import (context, decl, int_type, one_of, param_of, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_gauge = define_component(
	"gauge",
	description="widget-kit-inline v1 Gauge (added in crate 1.1.0).",
	alias="",
	params=decl({
		"reading": param_of(one_of(50, int_type.min(0).max(100))).describe("Gauge reading").default(50),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"crate": "widget-kit-inline",
				"line": "v1",
				"reading": fmt("{}", p.reading),
				"since": "1.1.0",
			},
		}),
	},
)
