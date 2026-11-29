"""raw-config, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_raw_config = define_component(
	"raw-config",
	description="Definition shipped as raw YAML rather than CUE.",
	alias="",
	params=decl({
		"value": param_of(one_of("raw", string_type)).describe("Value written into the rendered ConfigMap.").default("raw"),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"value": p.value,
				"renderedBy": "demo-store-v1-raw-config",
			},
		}),
	},
)
