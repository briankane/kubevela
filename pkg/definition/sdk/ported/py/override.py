"""override, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, define,
                                     each, eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"policy",
	"override",
	{
		"description": "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
		"params": decl({
			"components": cue_type("[...#PatchParams]").describe("Specify the overridden component configuration."),
			"selector": list_of(string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
		}),
	},
	helpers={
		"#PatchParams": {
			Doc("name?"): "+usage=Specify the name of the patch component, if empty, all components will be merged",
			"name?": cue("string"),
			Doc("type?"): "+usage=Specify the type of the patch component.",
			"type?": cue("string"),
			Doc("properties?"): "+usage=Specify the properties to override.",
			"properties?": cue("{...}"),
			Doc("traits?"): "+usage=Specify the traits to override.",
			"traits?": cue(r'''[...{
	// +usage=Specify the type of the trait to be patched.
	type: string
	// +usage=Specify the properties to override.
	properties?: {...}
	// +usage=Specify if the trait should be remove, default false
	disable: *false | bool
}]'''),
		},
	},
))
