// json-patch, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, listType, ne, not, objectType, or, paramOf, paramRefs, patchStrategy, rawParam, t } from "../../ts/typed";
import { defineTrait } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineTrait({
	name: "json-patch",
	more: {
		[Doc("patch")]: patchStrategy("jsonPatch"),
	},
	description: "Patch the output following Json Patch strategy, following RFC 6902.",
	labels: {
		"ui-hidden": "true",
	},
	podDisruptive: true,
	appliesTo: [
		"*",
	],
	params: decl({
		"operations": paramOf(listType(objectType)),
	}),
	patch: {
		operations: p.operations,
	},
}));
