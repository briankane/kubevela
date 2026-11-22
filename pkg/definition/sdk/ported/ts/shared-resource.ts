// shared-resource, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, listType, local, ne, not, optional, or, paramRefs, policySchema, rawParam, stringType, t, usage } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");
const selectorRule = def("SelectorRule");
const selectorRules = local("SelectorRules");

console.log(definePolicy({
	name: "shared-resource",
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
		// #SelectorRule is a rule that is only its selector.
		[selectorRule]: {
			[Doc("selector")]: usage("Specify how to select the targets of the rule"),
			selector: ruleSelector,
		},
		// SelectorRules is a policy whose rules are only selectors.
		[Let("SelectorRules")]: all(policySchema, {
			params: {
				rules: {
					type: cue("[...#SelectorRule]"),
				},
			},
		}),
	},
	with: [selectorRules],
	description: "Configure the resources to be sharable across applications.",
	params: decl({
		"rules": rawParam(String.raw`{
	description: "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)"
}`),
	}),
}));
