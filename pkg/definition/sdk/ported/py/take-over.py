"""take-over, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, call, context, cue, decl, each, eq,
                                     ne, not_, or_, param_refs, raw_param)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"take-over",
	helpers={
		# #RuleSelector picks the resources a rule of the resource policies applies to.
		"#RuleSelector": {
			Doc("componentNames?"): "+usage=Select resources by component names",
			"componentNames?": cue("[...string]"),
			Doc("componentTypes?"): "+usage=Select resources by component types",
			"componentTypes?": cue("[...string]"),
			Doc("oamTypes?"): "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
			"oamTypes?": cue("[...string]"),
			Doc("traitTypes?"): "+usage=Select resources by trait types",
			"traitTypes?": cue("[...string]"),
			Doc("resourceTypes?"): "+usage=Select resources by resource types (like Deployment)",
			"resourceTypes?": cue("[...string]"),
			Doc("resourceNames?"): "+usage=Select resources by their names",
			"resourceNames?": cue("[...string]"),
		},
		# #SelectorRule is a rule that is only its selector.
		"#SelectorRule": {
			Doc("selector"): "+usage=Specify how to select the targets of the rule",
			"selector": cue("#RuleSelector"),
		},
		# SelectorRules is a policy whose rules are only selectors.
		Let("SelectorRules"): all_of(cue("definition.#Policy"), {
			"params": {
				"rules": {
					"type": cue("[...#SelectorRule]"),
				},
			},
		}),
	},
	with_=[cue("SelectorRules")],
	description="Configure the resources to be able to take over when it belongs to no application.",
	params=decl({
		"rules": raw_param(r'''{
	description: "Specify the list of rules to control take over strategy at resource level.\nThe selected resource will be able to be taken over by the current application when the resource belongs to no\none."
}'''),
	}),
))
