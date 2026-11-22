// apply-once, generated from its CUE by structured.GenerateSDK.
import { context, decl, def, listType, marked, optional, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");

console.log(definePolicy({
	name: "apply-once",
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
	description: "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
	params: decl({
		"enable": t.bool().describe("Whether to enable apply-once for the whole application").default(false),
		"rules": paramOf(listType({
	[optional("selector")]: marked(ruleSelector).usage("Specify how to select the targets of the rule"),
	strategy: marked({
		[optional("affect")]: marked(stringType).usage("When the strategy takes effect,e.g. onUpdate、onStateKeep"),
		path: marked(listType(stringType)).usage("Specify the path of the resource that allow configuration drift"),
	}).usage("Specify the strategy for configuring the resource level configuration drift behaviour"),
})).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
	}),
}));
