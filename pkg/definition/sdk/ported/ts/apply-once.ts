// apply-once, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "apply-once",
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
	},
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
}));
