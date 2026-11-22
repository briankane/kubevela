// shared-resource, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, listType, ne, not, or, paramRefs, policySchema, rawParam, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "shared-resource",
	helpers: {
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		"#RuleSelector": {
			[Doc("componentNames?")]: "+usage=Select resources by component names",
			"componentNames?": listType(stringType),
			[Doc("componentTypes?")]: "+usage=Select resources by component types",
			"componentTypes?": listType(stringType),
			[Doc("oamTypes?")]: "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
			"oamTypes?": listType(stringType),
			[Doc("traitTypes?")]: "+usage=Select resources by trait types",
			"traitTypes?": listType(stringType),
			[Doc("resourceTypes?")]: "+usage=Select resources by resource types (like Deployment)",
			"resourceTypes?": listType(stringType),
			[Doc("resourceNames?")]: "+usage=Select resources by their names",
			"resourceNames?": listType(stringType),
		},
		// #SelectorRule is a rule that is only its selector.
		"#SelectorRule": {
			[Doc("selector")]: "+usage=Specify how to select the targets of the rule",
			selector: cue("#RuleSelector"),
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
	with: [cue("SelectorRules")],
	description: "Configure the resources to be sharable across applications.",
	params: decl({
		"rules": rawParam(String.raw`{
	description: "Specify the list of rules to control shared-resource strategy at resource level.\nThe selected resource will be sharable across applications. (That means multiple applications\ncan all read it without conflict, but only the first one can write it)"
}`),
	}),
}));
