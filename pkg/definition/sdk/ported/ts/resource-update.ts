// resource-update, generated from its CUE by structured.GenerateSDK.
import { context, decl, def, listType, marked, oneOf, optional, paramOf, paramRefs, stringType } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");

console.log(definePolicy({
	name: "resource-update",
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
	description: "Configure the update strategy for selected resources.",
	params: decl({
		"rules": paramOf(listType({
	selector: marked(ruleSelector).usage("Specify how to select the targets of the rule"),
	strategy: marked({
		op: marked(oneOf("replace").default("patch")).usage("Specify the op for updating target resources"),
		[optional("recreateFields")]: marked(listType(stringType)).usage("Specify which fields would trigger recreation when updated"),
	}).usage("The update strategy for the target resources"),
})).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
	}),
}));
