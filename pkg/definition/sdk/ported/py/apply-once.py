"""apply-once, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean
from vela_definitions.define import (context, decl, def_, list_type, marked, optional, param_of, param_refs,
                                     string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
ruleSelector = def_("RuleSelector")

print(define_policy(
	"apply-once",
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
	description="Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params=decl({
		"enable": boolean().describe("Whether to enable apply-once for the whole application").default(False),
		"rules": param_of(list_type({
	optional("selector"): marked(ruleSelector).usage("Specify how to select the targets of the rule"),
	"strategy": marked({
		optional("affect"): marked(string_type).usage("When the strategy takes effect,e.g. onUpdate、onStateKeep"),
		"path": marked(list_type(string_type)).usage("Specify the path of the resource that allow configuration drift"),
	}).usage("Specify the strategy for configuring the resource level configuration drift behaviour"),
})).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
	}),
))
