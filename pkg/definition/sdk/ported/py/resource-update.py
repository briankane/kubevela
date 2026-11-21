"""resource-update, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"policy",
	"resource-update",
	{
		"description": "Configure the update strategy for selected resources.",
		"params": decl({
			"rules": cue_type(r'''[...{
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
	// +usage=The update strategy for the target resources
	strategy: {
		// +usage=Specify the op for updating target resources
		op: *"patch" | "replace"
		// +usage=Specify which fields would trigger recreation when updated
		recreateFields?: [...string]
	}
}]''').describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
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
