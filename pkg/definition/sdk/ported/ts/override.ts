// override, generated from its CUE by structured.GenerateSDK.
import { all, and, boolType, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, listType, ne, not, objectType, optional, or, paramOf, paramRefs, rawParam, stringType, t, usage } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const patchParams = def("PatchParams");

console.log(definePolicy({
	name: "override",
	helpers: {
		[patchParams]: {
			[Doc(optional("name"))]: usage("Specify the name of the patch component, if empty, all components will be merged"),
			[optional("name")]: stringType,
			[Doc(optional("type"))]: usage("Specify the type of the patch component."),
			[optional("type")]: stringType,
			[Doc(optional("properties"))]: usage("Specify the properties to override."),
			[optional("properties")]: objectType,
			[Doc(optional("traits"))]: usage("Specify the traits to override."),
			[optional("traits")]: listType({
				[Doc("type")]: usage("Specify the type of the trait to be patched."),
				type: stringType,
				[Doc(optional("properties"))]: usage("Specify the properties to override."),
				[optional("properties")]: objectType,
				[Doc("disable")]: usage("Specify if the trait should be remove, default false"),
				disable: boolType.default(false),
			}),
		},
	},
	description: "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
	params: decl({
		"components": paramOf(listType(patchParams)).describe("Specify the overridden component configuration."),
		"selector": t.list(t.string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
	}),
}));
