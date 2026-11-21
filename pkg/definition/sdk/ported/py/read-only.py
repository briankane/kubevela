"""read-only, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"policy",
	"read-only",
	all_of(cue("SelectorRules"), {
		"description": "Configure the resources to be read-only in the application (no update / state-keep).",
		"params": decl({
			"rules": raw_param(r'''{
	description: "Specify the list of rules to control read only strategy at resource level.\nThe selected resource will be read-only to the current application. If the target resource does\nnot exist, error will be raised."
}'''),
		}),
	}),
	prelude=r'''// #RuleSelector picks the resources a rule of the resource policies applies to.
#RuleSelector: {
	// +usage=Select resources by component names
	componentNames?: [...string]
	// +usage=Select resources by component types
	componentTypes?: [...string]
	// +usage=Select resources by oamTypes (COMPONENT or TRAIT)
	oamTypes?: [...string]
	// +usage=Select resources by trait types
	traitTypes?: [...string]
	// +usage=Select resources by resource types (like Deployment)
	resourceTypes?: [...string]
	// +usage=Select resources by their names
	resourceNames?: [...string]
}

// #SelectorRule is a rule that is only its selector.
#SelectorRule: {
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
}

// SelectorRules is a policy whose rules are only selectors.
let SelectorRules = definition.#Policy & {
	params: rules: type: [...#SelectorRule]
}
''',
))
