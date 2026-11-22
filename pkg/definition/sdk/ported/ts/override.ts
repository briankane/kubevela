// override, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "override",
	helpers: {
		"#PatchParams": {
			[Doc("name?")]: "+usage=Specify the name of the patch component, if empty, all components will be merged",
			"name?": stringType,
			[Doc("type?")]: "+usage=Specify the type of the patch component.",
			"type?": stringType,
			[Doc("properties?")]: "+usage=Specify the properties to override.",
			"properties?": cue("{...}"),
			[Doc("traits?")]: "+usage=Specify the traits to override.",
			"traits?": cue(String.raw`[...{
	// +usage=Specify the type of the trait to be patched.
	type: string
	// +usage=Specify the properties to override.
	properties?: {...}
	// +usage=Specify if the trait should be remove, default false
	disable: *false | bool
}]`),
		},
	},
	description: "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
	params: decl({
		"components": t.cue("[...#PatchParams]").describe("Specify the overridden component configuration."),
		"selector": t.list(t.string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
	}),
}));
