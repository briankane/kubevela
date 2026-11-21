"""apply-once, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"policy",
	"apply-once",
	{
		"description": "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
		"params": decl({
			"enable": boolean().describe("Whether to enable apply-once for the whole application").default(False),
			"rules": cue_type(r'''[...{
	// +usage=Specify how to select the targets of the rule
	selector?: #RuleSelector
	// +usage=Specify the strategy for configuring the resource level configuration drift behaviour
	strategy: {
		// +usage=When the strategy takes effect,e.g. onUpdate、onStateKeep
		affect?: string
		// +usage=Specify the path of the resource that allow configuration drift
		path: [...string]
	}
}]''').describe("Specify the rules for configuring apply-once policy in resource level").optional(),
		}),
	},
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
''',
))
