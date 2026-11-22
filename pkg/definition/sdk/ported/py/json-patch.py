"""json-patch, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (Doc, context, decl, list_type, object_type, param_of, param_refs, patch_strategy)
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
