"""apply-once, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, list_type, ne, not_, optional, or_, param_of, param_refs, raw_param,
                                     string_type, usage)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
ruleSelector = def_("RuleSelector")

print(define_policy(
	"apply-once",
	helpers={
		# #RuleSelector picks the resources a rule of the resource policies applies to.
		ruleSelector: {
			Doc(optional("componentNames")): usage("Select resources by component names"),
			optional("componentNames"): list_type(string_type),
			Doc(optional("componentTypes")): usage("Select resources by component types"),
			optional("componentTypes"): list_type(string_type),
			Doc(optional("oamTypes")): usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
			optional("oamTypes"): list_type(string_type),
			Doc(optional("traitTypes")): usage("Select resources by trait types"),
			optional("traitTypes"): list_type(string_type),
			Doc(optional("resourceTypes")): usage("Select resources by resource types (like Deployment)"),
			optional("resourceTypes"): list_type(string_type),
			Doc(optional("resourceNames")): usage("Select resources by their names"),
			optional("resourceNames"): list_type(string_type),
		},
	},
	description="Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params=decl({
		"enable": boolean().describe("Whether to enable apply-once for the whole application").default(False),
		"rules": param_of(list_type({
	Doc(optional("selector")): usage("Specify how to select the targets of the rule"),
	optional("selector"): ruleSelector,
	Doc("strategy"): usage("Specify the strategy for configuring the resource level configuration drift behaviour"),
	"strategy": {
		Doc(optional("affect")): usage("When the strategy takes effect,e.g. onUpdate、onStateKeep"),
		optional("affect"): string_type,
		Doc("path"): usage("Specify the path of the resource that allow configuration drift"),
		"path": list_type(string_type),
	},
})).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
	}),
))
