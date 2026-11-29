"""bucket, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_bucket = define_component(
	"bucket",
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
			"data": {
				"origin": "inline-kit",
			},
		}),
	},
)
