// topology, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "topology",
	description: "Describe the destination where components should be deployed to.",
	params: decl({
		"clusters": t.list(t.string()).describe("Specify the names of the clusters to select.").optional(),
		"clusterLabelSelector": t.cue(String.raw`{
	[string]: string
}`).describe("Specify the label selector for clusters").optional(),
		"allowEmpty": t.bool().describe("Ignore empty cluster error").optional(),
		"clusterSelector": t.cue(String.raw`{
	[string]: string
}`).describe("Deprecated: Use clusterLabelSelector instead.").optional(),
		"namespace": t.string().describe("Specify the target namespace to deploy in the selected clusters, default inherit the original namespace.").optional(),
	}),
}));
