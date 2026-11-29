"""widget, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1beta1_widget = define_component(
	"widget",
	description="widget-kit-inline v1beta1 preview Widget (line disabled).",
	params=decl({
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"line": "v1beta1",
			},
		}),
	},
)
