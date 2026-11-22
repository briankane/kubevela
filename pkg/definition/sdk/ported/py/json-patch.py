"""json-patch, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (context, decl, list_type, marked, object_type, param_of, param_refs)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()

print(define_trait(
	"json-patch",
	more={
		"patch": marked({
			"operations": p.operations,
		}).patch_strategy("jsonPatch"),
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
))
