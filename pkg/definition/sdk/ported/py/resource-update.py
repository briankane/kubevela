"""resource-update, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (context, decl, def_, list_type, marked, one_of, optional, param_of, param_refs,
                                     string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
ruleSelector = def_("RuleSelector")

print(define_policy(
	"resource-update",
	helpers={
		# #RuleSelector picks the resources a rule of the resource policies applies to.
		ruleSelector: {
			optional("componentNames"): marked(list_type(string_type)).usage("Select resources by component names"),
			optional("componentTypes"): marked(list_type(string_type)).usage("Select resources by component types"),
			optional("oamTypes"): marked(list_type(string_type)).usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
			optional("traitTypes"): marked(list_type(string_type)).usage("Select resources by trait types"),
			optional("resourceTypes"): marked(list_type(string_type)).usage("Select resources by resource types (like Deployment)"),
			optional("resourceNames"): marked(list_type(string_type)).usage("Select resources by their names"),
		},
	},
	description="Configure the update strategy for selected resources.",
	params=decl({
		"rules": param_of(list_type({
	"selector": marked(ruleSelector).usage("Specify how to select the targets of the rule"),
	"strategy": marked({
		"op": marked(one_of("replace").default("patch")).usage("Specify the op for updating target resources"),
		optional("recreateFields"): marked(list_type(string_type)).usage("Specify which fields would trigger recreation when updated"),
	}).usage("The update strategy for the target resources"),
})).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
	}),
))
