"""e2e-widget, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_e2e_widget = define_component(
	"e2e-widget",
	description="A trivial component that renders a single ConfigMap, used as an e2e crate fixture.",
	params=decl({
		"message": param_of(one_of("hello from e2e-widget", string_type)).describe("message is the value stored in the ConfigMap.").default("hello from e2e-widget"),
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
