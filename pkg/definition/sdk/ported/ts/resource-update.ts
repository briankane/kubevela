// resource-update, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, listType, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "resource-update",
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
	},
	description: "Configure the update strategy for selected resources.",
	params: decl({
		"rules": t.cue(String.raw`[...{
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
	// +usage=The update strategy for the target resources
	strategy: {
		// +usage=Specify the op for updating target resources
		op: *"patch" | "replace"
		// +usage=Specify which fields would trigger recreation when updated
		recreateFields?: [...string]
	}
}]`).describe("Specify the list of rules to control resource update strategy at resource level.").optional(),
	}),
}));
