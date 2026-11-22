"""override, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, bool_type, call, context, cue, decl,
                                     def_, each, eq, list_type, ne, not_, object_type, optional, or_, param_of,
                                     param_refs, raw_param, string_type, usage)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
patchParams = def_("PatchParams")

print(define_policy(
	"override",
	helpers={
		patchParams: {
			Doc(optional("name")): usage("Specify the name of the patch component, if empty, all components will be merged"),
			optional("name"): string_type,
			Doc(optional("type")): usage("Specify the type of the patch component."),
			optional("type"): string_type,
			Doc(optional("properties")): usage("Specify the properties to override."),
			optional("properties"): object_type,
			Doc(optional("traits")): usage("Specify the traits to override."),
			optional("traits"): list_type({
				Doc("type"): usage("Specify the type of the trait to be patched."),
				"type": string_type,
				Doc(optional("properties")): usage("Specify the properties to override."),
				optional("properties"): object_type,
				Doc("disable"): usage("Specify if the trait should be remove, default false"),
				"disable": bool_type.default(False),
			}),
		},
	},
	description="Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
	params=decl({
		"components": param_of(list_type(patchParams)).describe("Specify the overridden component configuration."),
		"selector": list_of(string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
	}),
))
