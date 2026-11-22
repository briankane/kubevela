"""garbage-collect, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, each, eq,
                                     list_type, ne, not_, or_, param_refs, raw_param, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()

print(define_policy(
	"garbage-collect",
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
	description="Configure the garbage collect behaviour for the application.",
	params=decl({
		"applicationRevisionLimit": integer().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
		"keepLegacyResource": boolean().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(False),
		"continueOnFailure": boolean().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(False),
		"rules": cue_type(r'''[...{
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
	// +usage=Specify the strategy for target resource to recycle
	strategy: *"onAppUpdate" | "onAppDelete" | "never"
	// +usage=Specify the deletion propagation strategy for target resource to delete
	propagation?: "orphan" | "cascading"
}]''').describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
	}),
))
