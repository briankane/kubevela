// resource-update, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, listType, ne, not, oneOf, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");

console.log(definePolicy({
	name: "resource-update",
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
	description: "Configure the update strategy for selected resources.",
	params: decl({
		"rules": paramOf(listType({
	[Doc("selector")]: usage("Specify how to select the targets of the rule"),
	selector: ruleSelector,
	[Doc("strategy")]: usage("The update strategy for the target resources"),
	strategy: {
		[Doc("op")]: usage("Specify the op for updating target resources"),
		op: oneOf("replace").default("patch"),
		[Doc(optional("recreateFields"))]: usage("Specify which fields would trigger recreation when updated"),
		[optional("recreateFields")]: listType(stringType),
	},
})).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
	}),
}));
