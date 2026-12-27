// topology, generated from its CUE by structured.GenerateSDK.
import { context, decl, mapType, paramOf, paramRefs, stringType, t } from "../../ts/typed";
import { definePolicy } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(definePolicy({
	name: "topology",
	description: "Describe the destination where components should be deployed to.",
	params: decl({
		"environment": t.string().describe("Deploy to an environment of the project, on all its clusters or the ones selected below").optional(),
		"targets": t.list(t.string()).describe("Deploy to targets set up on the project or its Tenant. Use on their own").optional(),
		"clusters": t.list(t.string()).describe("Specify the names of the clusters to select.").optional(),
		"clusterLabelSelector": paramOf(mapType(stringType)).describe("Specify the label selector for clusters").optional(),
		"allowEmpty": t.bool().describe("Ignore empty cluster error").optional(),
		"clusterSelector": paramOf(mapType(stringType)).describe("Deprecated: Use clusterLabelSelector instead.").optional(),
		"namespace": t.string().describe("The namespace by its raw name, where no environment is given; the Application's own by default").optional(),
	}),
}));
