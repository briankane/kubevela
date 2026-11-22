"""apply-once, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     list_type, ne, not_, or_, param_refs, raw_param, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"apply-once",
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
	},
	description="Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params=decl({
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
))
