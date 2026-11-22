// replication, generated from its CUE by structured.GenerateSDK.
import { context, decl, paramRefs, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "replication",
	description: "Describe the configuration to replicate components when deploying resources, it only works with specified `deploy` step in workflow.",
	params: decl({
		"keys": t.list(t.string()).describe("Spicify the keys of replication. Every key coresponds to a replication components"),
		"selector": t.list(t.string()).describe("Specify the components which will be replicated.").optional(),
	}),
}));
