"""override, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import list_of, string
from vela_definitions.define import (bool_type, context, decl, def_, list_type, marked, object_type, optional, param_of,
                                     param_refs, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
patchParams = def_("PatchParams")

print(define_policy(
	"override",
	helpers={
		patchParams: {
			optional("name"): marked(string_type).usage("Specify the name of the patch component, if empty, all components will be merged"),
			optional("type"): marked(string_type).usage("Specify the type of the patch component."),
			optional("properties"): marked(object_type).usage("Specify the properties to override."),
			optional("traits"): marked(list_type({
				"type": marked(string_type).usage("Specify the type of the trait to be patched."),
				optional("properties"): marked(object_type).usage("Specify the properties to override."),
				"disable": marked(bool_type.default(False)).usage("Specify if the trait should be remove, default false"),
			})).usage("Specify the traits to override."),
		},
	},
	description="Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
	params=decl({
		"components": param_of(list_type(patchParams)).describe("Specify the overridden component configuration."),
		"selector": list_of(string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
	}),
))
