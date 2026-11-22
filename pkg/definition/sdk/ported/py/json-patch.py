"""json-patch, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"json-patch",
	{
		"description": "Patch the output following Json Patch strategy, following RFC 6902.",
		"labels": {
			"ui-hidden": "true",
		},
		"podDisruptive": True,
		"appliesTo": [
			"*",
		],
		"params": decl({
			"operations": cue_type("[...{...}]"),
		}),
		Doc("patch"): "+patchStrategy=jsonPatch",
		"patch": {
			"operations": p.operations,
		},
	},
))
