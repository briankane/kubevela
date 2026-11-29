"""default, decompiled by structured.DecompileCrate."""
from vela_definitions.core import fmt
from vela_definitions.define import (bool_type, context, decl, int_type, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_component
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_default = define_component(
	"default",
	description="A component named default.",
	params=decl({
		"class": param_of(one_of("c", string_type)).default("c"),
		"type": param_of(one_of("t", string_type)).default("t"),
		"fn": param_of(one_of("f", string_type)).default("f"),
		"match": param_of(one_of("m", string_type)).default("m"),
		"object": param_of(one_of("o", string_type)).default("o"),
		"in": param_of(one_of("i", string_type)).default("i"),
		"is": param_of(one_of("is", string_type)).default("is"),
		"self": param_of(one_of("s", string_type)).default("s"),
		"val": param_of(one_of("v", string_type)).default("v"),
		"let": param_of(one_of("l", string_type)).default("l"),
		"None": param_of(one_of("n", string_type)).default("n"),
		"true": param_of(one_of(True, bool_type)).default(True),
		"max-replicas": param_of(one_of(3, int_type)).default(3),
	}),
	workload={
		"type": "autodetects.core.oam.dev",
		"resource": config_map({
			"metadata": {
				"name": ctx.name,
			},
			"data": {
				"class": p["class"],
				"type": p.type,
				"fn": p.fn,
				"match": p.match,
				"object": p.object,
				"in": p["in"],
				"is": p["is"],
				"self": p.self,
				"val": p.val,
				"let": p.let,
				"None": p["None"],
				"true": fmt("{}", p.true),
				"max-replicas": fmt("{}", p["max-replicas"]),
			},
		}),
	},
)
