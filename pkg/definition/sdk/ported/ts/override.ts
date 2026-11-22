// override, generated from its CUE by structured.GenerateSDK.
import { boolType, context, decl, def, listType, marked, objectType, optional, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const patchParams = def("PatchParams");

console.log(definePolicy({
	name: "override",
	helpers: {
		[patchParams]: {
			[optional("name")]: marked(stringType).usage("Specify the name of the patch component, if empty, all components will be merged"),
			[optional("type")]: marked(stringType).usage("Specify the type of the patch component."),
			[optional("properties")]: marked(objectType).usage("Specify the properties to override."),
			[optional("traits")]: marked(listType({
				type: marked(stringType).usage("Specify the type of the trait to be patched."),
				[optional("properties")]: marked(objectType).usage("Specify the properties to override."),
				disable: marked(boolType.default(false)).usage("Specify if the trait should be remove, default false"),
			})).usage("Specify the traits to override."),
		},
	},
	description: "Describe the configuration to override when deploying resources, it only works with specified `deploy` step in workflow.",
	params: decl({
		"components": paramOf(listType(patchParams)).describe("Specify the overridden component configuration."),
		"selector": t.list(t.string()).describe("Specify a list of component names to use, if empty, all components will be selected.").optional(),
	}),
}));
