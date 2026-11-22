// replication, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "policy",
	name: "replication",
	spec: {
		description: "Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow.",
		params: decl({
			"keys": t.list(t.string()).describe("Spicify the keys of replication. Every key coresponds to a replication components"),
			"selector": t.list(t.string()).describe("Specify the components which will be replicated.").optional(),
		}),
	},
}));
