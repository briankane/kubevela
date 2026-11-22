"""json-patch, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     list_type, ne, not_, object_type, or_, param_of, param_refs, patch_strategy,
                                     raw_param)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"json-patch",
	more={
		Doc("patch"): patch_strategy("jsonPatch"),
	},
	description="Patch the output following Json Patch strategy, following RFC 6902.",
	labels={
		"ui-hidden": "true",
	},
	podDisruptive=True,
	appliesTo=[
		"*",
	],
	params=decl({
		"operations": param_of(list_type(object_type)),
	}),
	patch={
		"operations": p.operations,
	},
))
