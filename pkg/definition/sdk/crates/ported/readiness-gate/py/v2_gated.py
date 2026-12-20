"""gated, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v2_gated = define_component(
	"gated",
	description="A trivial component that renders a single ConfigMap, installed only once its auxiliary tier is ready.",
	params=decl({
		"message": param_of(one_of("hello from the readiness gate", string_type)).describe("message is the value stored in the ConfigMap.").default("hello from the readiness gate"),
	}),
	workload={
		"definition": config_map({}),
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"widget": p.message,
			},
		}),
	},
)
