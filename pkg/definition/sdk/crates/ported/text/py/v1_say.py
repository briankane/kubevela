"""say, decompiled by structured.DecompileCrate."""
from vela_definitions.core import fmt
from vela_definitions.define import (call, context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_say = define_component(
	"say",
	description="Says \"hello\" in üñíçødé, with a\nsecond line and a \\backslash.",
	labels={
		"custom.definition.oam.dev/emoji": "rocket",
	},
	params=decl({
		"greeting": param_of(one_of("héllo \"world\"\n\tand a tab", string_type)).describe("A greeting, in \"quotes\" and üñíçødé, or none at all. Then call(it) or not(it).").default("héllo \"world\"\n\tand a tab"),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"greeting": p.greeting,
				"with-dash": fmt("{}-x", p.greeting),
				"raw": "no \\(interpolation) here",
			},
		}),
	},
)
