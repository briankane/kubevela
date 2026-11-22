// read-only, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "read-only",
	helpers: {
		// #RuleSelector picks the resources a rule of the resource policies applies to.
		"#RuleSelector": {
			[Doc("componentNames?")]: "+usage=Select resources by component names",
			"componentNames?": cue("[...string]"),
			[Doc("componentTypes?")]: "+usage=Select resources by component types",
			"componentTypes?": cue("[...string]"),
			[Doc("oamTypes?")]: "+usage=Select resources by oamTypes (COMPONENT or TRAIT)",
			"oamTypes?": cue("[...string]"),
			[Doc("traitTypes?")]: "+usage=Select resources by trait types",
			"traitTypes?": cue("[...string]"),
			[Doc("resourceTypes?")]: "+usage=Select resources by resource types (like Deployment)",
			"resourceTypes?": cue("[...string]"),
			[Doc("resourceNames?")]: "+usage=Select resources by their names",
			"resourceNames?": cue("[...string]"),
		},
		// #SelectorRule is a rule that is only its selector.
		"#SelectorRule": {
			[Doc("selector")]: "+usage=Specify how to select the targets of the rule",
			selector: cue("#RuleSelector"),
		},
		// SelectorRules is a policy whose rules are only selectors.
		[Let("SelectorRules")]: all(cue("definition.#Policy"), {
			params: {
				rules: {
					type: cue("[...#SelectorRule]"),
				},
			},
		}),
	},
	with: [cue("SelectorRules")],
	description: "Configure the resources to be read-only in the application (no update / state-keep).",
	params: decl({
		"rules": rawParam(String.raw`{
	description: "Specify the list of rules to control read only strategy at resource level.\nThe selected resource will be read-only to the current application. If the target resource does\nnot exist, error will be raised."
}`),
	}),
}));
