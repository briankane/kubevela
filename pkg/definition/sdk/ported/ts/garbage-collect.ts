// garbage-collect, generated from its CUE by structured.GenerateSDK.
import { context, decl, def, enumType, listType, marked, oneOf, optional, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");

console.log(definePolicy({
	name: "garbage-collect",
	helpers: {
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		[ruleSelector]: {
			[optional("componentNames")]: marked(listType(stringType)).usage("Select resources by component names"),
			[optional("componentTypes")]: marked(listType(stringType)).usage("Select resources by component types"),
			[optional("oamTypes")]: marked(listType(stringType)).usage("Select resources by oamTypes (COMPONENT or TRAIT)"),
			[optional("traitTypes")]: marked(listType(stringType)).usage("Select resources by trait types"),
			[optional("resourceTypes")]: marked(listType(stringType)).usage("Select resources by resource types (like Deployment)"),
			[optional("resourceNames")]: marked(listType(stringType)).usage("Select resources by their names"),
		},
	},
	description: "Configure the garbage collect behaviour for the application.",
	params: decl({
		"applicationRevisionLimit": t.int().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
		"keepLegacyResource": t.bool().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(false),
		"continueOnFailure": t.bool().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(false),
		"rules": paramOf(listType({
	selector: marked(ruleSelector).usage("Specify how to select the targets of the rule"),
	strategy: marked(oneOf("onAppDelete", "never").default("onAppUpdate")).usage("Specify the strategy for target resource to recycle"),
	[optional("propagation")]: marked(enumType("orphan", "cascading")).usage("Specify the deletion propagation strategy for target resource to delete"),
})).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
	}),
}));
