"""a-rather-long-definition-name, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1alpha1_a_rather_long_definition_name = define_component(
	"a-rather-long-definition-name",
	description="Installed as a name of 76 characters.",
	params=decl({
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"ok": "yes",
			},
		}),
	},
)
