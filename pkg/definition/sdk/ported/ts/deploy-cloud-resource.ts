// deploy-cloud-resource, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, def, Doc, each, eq, For, If, Let, local, ne, not, or, paramRefs, paramsSchema, rawParam, stringType, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const envBindingParams = def("EnvBindingParams");
const thisApp = def("ThisApp");
const cloudResourceStep = local("CloudResourceStep");

console.log(defineWorkflowStep({
	name: "deploy-cloud-resource",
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
		[thisApp]: cue(String.raw`{
	namespace: context.namespace
	name:      context.name
	...
}`),
		[Let("CloudResourceStep")]: all(workflowStepSchema, {
			category: "Application Delivery",
			scope: "Application",
			params: envBindingParams,
		}),
	},
	with: [cloudResourceStep],
	description: "Deploy cloud resource and deliver secret to multi clusters.",
	// Declared here so run can read it: a reference resolves lexically.
	params: envBindingParams,
	run: {
		app: all(cue("op.#DeployCloudResource"), thisApp, {
			env: p.env,
			policy: p.policy,
		}),
	},
}));
