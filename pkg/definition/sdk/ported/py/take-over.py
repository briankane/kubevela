"""take-over, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (Let, context, decl, def_, list_type, local, marked, optional, param_refs,
                                     policy_schema, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
ruleSelector = def_("RuleSelector")
selectorRule = def_("SelectorRule")
selectorRules = local("SelectorRules")

print(define_policy(
	"take-over",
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
		# #SelectorRule is a rule that is only its selector.
		selectorRule: {
			"selector": marked(ruleSelector).usage("Specify how to select the targets of the rule"),
		},
		# SelectorRules is a policy whose rules are only selectors.
		Let("SelectorRules"): policy_schema.with_({
			"params": {
				"rules": {
					"type": list_type(selectorRule),
				},
			},
		}),
	},
	with_=[selectorRules],
	description="Configure the resources to be able to take over when it belongs to no application.",
	params=decl({
		"rules": {
			"description": "Specify the list of rules to control take over strategy at resource level.\nThe selected resource will be able to be taken over by the current application when the resource belongs to no\none.",
		},
	}),
))
