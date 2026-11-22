// garbage-collect, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, enumType, eq, For, If, Let, listType, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");

console.log(definePolicy({
	name: "garbage-collect",
	helpers: {
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		[ruleSelector]: {
			[Doc(optional("componentNames"))]: usage("Select resources by component names"),
			[optional("componentNames")]: listType(stringType),
			[Doc(optional("componentTypes"))]: usage("Select resources by component types"),
			[optional("componentTypes")]: listType(stringType),
			[Doc(optional("oamTypes"))]: usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
			[optional("oamTypes")]: listType(stringType),
			[Doc(optional("traitTypes"))]: usage("Select resources by trait types"),
			[optional("traitTypes")]: listType(stringType),
			[Doc(optional("resourceTypes"))]: usage("Select resources by resource types (like Deployment)"),
			[optional("resourceTypes")]: listType(stringType),
			[Doc(optional("resourceNames"))]: usage("Select resources by their names"),
			[optional("resourceNames")]: listType(stringType),
		},
	},
	description: "Configure the garbage collect behaviour for the application.",
	params: decl({
		"applicationRevisionLimit": t.int().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
		"keepLegacyResource": t.bool().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(false),
		"continueOnFailure": t.bool().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(false),
		"rules": paramOf(listType({
	[Doc("selector")]: usage("Specify how to select the targets of the rule"),
	selector: ruleSelector,
	[Doc("strategy")]: usage("Specify the strategy for target resource to recycle"),
	strategy: oneOf("onAppDelete", "never").default("onAppUpdate"),
	[Doc(optional("propagation"))]: usage("Specify the deletion propagation strategy for target resource to delete"),
	[optional("propagation")]: enumType("orphan", "cascading"),
})).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
	}),
}));
