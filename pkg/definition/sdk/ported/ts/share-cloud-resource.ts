// share-cloud-resource, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, listType, local, ne, not, open, optional, or, paramOf, paramRefs, paramsSchema, rawParam, stringType, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { op } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const envBindingParams = def("EnvBindingParams");
const thisApp = def("ThisApp");
const cloudResourceStep = local("CloudResourceStep");

console.log(defineWorkflowStep({
	name: "share-cloud-resource",
	imports: ["vela/op"],
	helpers: {
		// The env-binding policy and env a cloud resource is delivered through.
		[envBindingParams]: all(paramsSchema, {
			policy: {
				type: stringType,
				default: "",
				description: "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used",
			},
			env: {
				type: stringType,
				required: true,
				description: "Declare the name of the env in policy",
			},
		}),
		// The Application the step runs in.
		[thisApp]: open({
			namespace: ctx.namespace,
			name: ctx.name,
		}),
		[Let("CloudResourceStep")]: all(workflowStepSchema, {
			category: "Application Delivery",
			scope: "Application",
			params: envBindingParams,
		}),
	},
	with: [cloudResourceStep],
	description: "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.",
	params: decl({
		"placements": paramOf(listType({
	[optional("namespace")]: stringType,
	[optional("cluster")]: stringType,
})).describe("Declare the location to bind"),
	}),
	run: {
		app: all(op.ShareCloudResource, thisApp, {
			env: p.env,
			policy: p.policy,
			placements: p.placements,
		}),
	},
}));
