"""garbage-collect, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, enum_type, eq, list_type, ne, not_, one_of, optional, or_, param_of,
                                     param_refs, raw_param, string_type, usage)
from vela_definitions.roles import define_policy

p = param_refs()
ctx = context()
ruleSelector = def_("RuleSelector")

print(define_policy(
	"garbage-collect",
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
	description="Configure the garbage collect behaviour for the application.",
	params=decl({
		"applicationRevisionLimit": integer().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
		"keepLegacyResource": boolean().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(False),
		"continueOnFailure": boolean().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(False),
		"rules": param_of(list_type({
	Doc("selector"): usage("Specify how to select the targets of the rule"),
	"selector": ruleSelector,
	Doc("strategy"): usage("Specify the strategy for target resource to recycle"),
	"strategy": one_of("onAppDelete", "never").default("onAppUpdate"),
	Doc(optional("propagation")): usage("Specify the deletion propagation strategy for target resource to delete"),
	optional("propagation"): enum_type("orphan", "cascading"),
})).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
	}),
))
