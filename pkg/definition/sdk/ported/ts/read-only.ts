// read-only, generated from its CUE by structured.GenerateSDK.
import { context, decl, def, Let, listType, local, marked, optional, paramRefs, policySchema, stringType } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const ruleSelector = def("RuleSelector");
const selectorRule = def("SelectorRule");
const selectorRules = local("SelectorRules");

console.log(definePolicy({
	name: "read-only",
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
		// #SelectorRule is a rule that is only its selector.
		[selectorRule]: {
			selector: marked(ruleSelector).usage("Specify how to select the targets of the rule"),
		},
		// SelectorRules is a policy whose rules are only selectors.
		[Let("SelectorRules")]: policySchema.with({
			params: {
				rules: {
					type: listType(selectorRule),
				},
			},
		}),
	},
	with: [selectorRules],
	description: "Configure the resources to be read-only in the application (no update / state-keep).",
	params: decl({
		"rules": {
			description: "Specify the list of rules to control read only strategy at resource level.\nThe selected resource will be read-only to the current application. If the target resource does\nnot exist, error will be raised.",
		},
	}),
}));
