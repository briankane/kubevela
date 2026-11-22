"""shared-resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     list_type, ne, not_, or_, param_refs, policy_schema, raw_param, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"shared-resource",
	helpers={
		# #RuleSelector picks the resources a rule of the resource policies applies to.
		"#RuleSelector": {
			Doc("componentNames?"): "+usage=Select resources by component names",
			"componentNames?": list_type(string_type),
			Doc("componentTypes?"): "+usage=Select resources by component types",
			"componentTypes?": list_type(string_type),
			Doc("oamTypes?"): "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
			"oamTypes?": list_type(string_type),
			Doc("traitTypes?"): "+usage=Select resources by trait types",
			"traitTypes?": list_type(string_type),
			Doc("resourceTypes?"): "+usage=Select resources by resource types (like Deployment)",
			"resourceTypes?": list_type(string_type),
			Doc("resourceNames?"): "+usage=Select resources by their names",
			"resourceNames?": list_type(string_type),
		},
		# #SelectorRule is a rule that is only its selector.
		"#SelectorRule": {
			Doc("selector"): "+usage=Specify how to select the targets of the rule",
			"selector": cue("#RuleSelector"),
		},
		# SelectorRules is a policy whose rules are only selectors.
		Let("SelectorRules"): all_of(policy_schema, {
			"params": {
				"rules": {
					"type": cue("[...#SelectorRule]"),
				},
			},
		}),
	},
	with_=[cue("SelectorRules")],
	description="Configure the resources to be sharable across applications.",
	params=decl({
		"rules": raw_param(r'''{
	description: "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)"
}'''),
	}),
))
