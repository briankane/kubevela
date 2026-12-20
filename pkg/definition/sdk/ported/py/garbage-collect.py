"""garbage-collect, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, integer
from vela_definitions.define import (If, context, decl, def_, enum_type, list_type, marked, one_of, optional, param_of,
                                     param_refs, string_type)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
ruleSelector = def_("RuleSelector")

print(define_policy(
	"garbage-collect",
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
	description="Configure the garbage collect behaviour for the application.",
	params=decl({
		"applicationRevisionLimit": integer().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
		"keepLegacyResource": boolean().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(False),
		"continueOnFailure": boolean().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(False),
		"rules": param_of(list_type({
	"selector": marked(ruleSelector).usage("Specify how to select the targets of the rule"),
	"strategy": marked(one_of("onAppDelete", "never").default("onAppUpdate")).usage("Specify the strategy for target resource to recycle"),
	optional("propagation"): marked(enum_type("orphan", "cascading")).usage("Specify the deletion propagation strategy for target resource to delete"),
})).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
	}),
))
