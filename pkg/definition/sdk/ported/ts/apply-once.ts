// apply-once, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, listType, ne, not, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");

console.log(definePolicy({
	name: "apply-once",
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
	description: "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params: decl({
		"enable": t.bool().describe("Whether to enable apply-once for the whole application").default(false),
		"rules": paramOf(listType({
	[Doc(optional("selector"))]: usage("Specify how to select the targets of the rule"),
	[optional("selector")]: ruleSelector,
	[Doc("strategy")]: usage("Specify the strategy for configuring the resource level configuration drift behaviour"),
	strategy: {
		[Doc(optional("affect"))]: usage("When the strategy takes effect,e.g. onUpdate、onStateKeep"),
		[optional("affect")]: stringType,
		[Doc("path")]: usage("Specify the path of the resource that allow configuration drift"),
		path: listType(stringType),
	},
})).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
	}),
}));
