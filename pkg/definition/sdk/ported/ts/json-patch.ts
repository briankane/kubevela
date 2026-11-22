// json-patch, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "json-patch",
	spec: {
		description: "Patch the output following Json Patch strategy, following RFC 6902.",
		labels: {
			"ui-hidden": "true",
		},
		podDisruptive: true,
		appliesTo: [
			"*",
		],
		params: decl({
			"operations": t.cue("[...{...}]"),
		}),
		[Doc("patch")]: "+patchStrategy=jsonPatch",
		patch: {
			operations: p.operations,
		},
	},
}));
