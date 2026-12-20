"""archive, decompiled by structured.DecompileCrate."""
from vela_definitions.core import string
from vela_definitions.define import (context, decl, param_refs)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_archive = define_component(
	"archive",
	description="Cold storage capability, added in crate version 1.1.0.",
	params=decl({
		"name": string(),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"archive": p.name,
				"renderedBy": "demo-store-v1-archive",
			},
		}),
	},
)
