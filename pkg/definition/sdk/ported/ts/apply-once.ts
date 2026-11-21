// apply-once, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "policy",
	name: "apply-once",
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
`,
	spec: {
		description: "Allow configuration drift for applied resources, delivery the resource without continuously reconciliation.",
		params: decl({
			"enable": t.bool().describe("Whether to enable apply-once for the whole application").default(false),
			"rules": t.cue(String.raw`[...{
	// +usage=Specify how to select the targets of the rule
	selector?: #RuleSelector
	// +usage=Specify the strategy for configuring the resource level configuration drift behaviour
	strategy: {
		// +usage=When the strategy takes effect,e.g. onUpdate、onStateKeep
		affect?: string
		// +usage=Specify the path of the resource that allow configuration drift
		path: [...string]
	}
}]`).describe("Specify the rules for configuring apply-once policy in resource level").optional(),
		}),
	},
}));
