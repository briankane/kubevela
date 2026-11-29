// json-patch, generated from its CUE by structured.GenerateSDK.
import { context, decl, listType, marked, objectType, paramOf, paramRefs } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "json-patch",
	description: "Patch the output following Json Patch strategy, following RFC 6902.",
	labels: {
		"ui-hidden": "true",
	},
	params: decl({
		"operations": paramOf(listType(objectType)),
	}),
	podDisruptive: true,
	appliesTo: [
		"*",
	],
	patch: marked({
		operations: p.operations,
	}).patchStrategy("jsonPatch"),
}));
