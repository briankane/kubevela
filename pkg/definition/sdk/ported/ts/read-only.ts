// read-only, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "policy",
	name: "read-only",
	prelude: String.raw`// #RuleSelector picks the resources a rule of the resource policies applies to.
#RuleSelector: {
	// +usage=Select resources by component names
	componentNames?: [...string]
	// +usage=Select resources by component types
	componentTypes?: [...string]
	// +usage=Select resources by oamTypes (COMPONENT or TRAIT)
	oamTypes?: [...string]
	// +usage=Select resources by trait types
	traitTypes?: [...string]
	// +usage=Select resources by resource types (like Deployment)
	resourceTypes?: [...string]
	// +usage=Select resources by their names
	resourceNames?: [...string]
}

// #SelectorRule is a rule that is only its selector.
#SelectorRule: {
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
}

// SelectorRules is a policy whose rules are only selectors.
let SelectorRules = definition.#Policy & {
	params: rules: type: [...#SelectorRule]
}
`,
	spec: all(cue("SelectorRules"), {
		description: "Configure the resources to be read-only in the application (no update / state-keep).",
		params: decl({
			"rules": rawParam(String.raw`{
	description: "Specify the list of rules to control read only strategy at resource level.\nThe selected resource will be read-only to the current application. If the target resource does\nnot exist, error will be raised."
}`),
		}),
	}),
}));
