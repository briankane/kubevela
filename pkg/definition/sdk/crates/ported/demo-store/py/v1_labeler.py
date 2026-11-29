"""labeler, decompiled by structured.DecompileCrate."""
from vela_definitions.define import (context, decl, key, map_type, obj_for_kv, param_of, param_refs, spread,
                                     string_type)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

v1_labeler = define_trait(
	"labeler",
	description="Adds labels to the component's rendered workload.",
	params=decl({
		"labels": param_of(map_type(string_type)).describe("Labels merged onto the workload's metadata."),
	}),
	podDisruptive=False,
	appliesTo=[
		"*",
	],
	# A trait template uses "patch" to modify the component's output
	# in place, rather than "output" to render a new resource.
	patch={
		"metadata": {
			"labels": {
				**spread(obj_for_kv(p.labels, lambda key_, label: {
						key(key_): label,
					})),
			},
		},
	},
)
