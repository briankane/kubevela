"""note, decompiled by structured.DecompileCrate."""
from vela_definitions.core import fmt
from vela_definitions.define import (context, decl, one_of, param_of, param_refs, string_type)
from vela_definitions.roles import define_trait
from vela_definitions.kinds import config_map

p = param_refs()
ctx = context()

v1_note = define_trait(
	"note",
	description="Writes a ConfigMap note next to the component.",
	params=decl({
		"text": param_of(one_of("noted by widget-kit-inline v1", string_type)).describe("Text stored in the note").default("noted by widget-kit-inline v1"),
	}),
	outputs={
		"note": {
			"resource": config_map({
				"metadata": {
					"name": fmt("{}-note", ctx.name),
				},
				"data": {
					"text": p.text,
				},
			}),
		},
	},
	podDisruptive=False,
)
