// garbage-collect, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, listType, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "garbage-collect",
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
	description: "Configure the garbage collect behaviour for the application.",
	params: decl({
		"applicationRevisionLimit": t.int().describe("If set, it will override the default revision limit number and customize this number for the current application").optional(),
		"keepLegacyResource": t.bool().describe("If is set, outdated versioned resourcetracker will not be recycled automatically, outdated resources will be kept until resourcetracker be deleted manually").default(false),
		"continueOnFailure": t.bool().describe("If is set, continue to execute gc when the workflow fails, by default gc will be executed only after the workflow succeeds").default(false),
		"rules": t.cue(String.raw`[...{
	// +usage=Specify how to select the targets of the rule
	selector: #RuleSelector
	// +usage=Specify the strategy for target resource to recycle
	strategy: *"onAppUpdate" | "onAppDelete" | "never"
	// +usage=Specify the deletion propagation strategy for target resource to delete
	propagation?: "orphan" | "cascading"
}]`).describe("Specify the list of rules to control gc strategy at resource level, if one resource is controlled by multiple rules, first rule will be used").optional(),
	}),
}));
