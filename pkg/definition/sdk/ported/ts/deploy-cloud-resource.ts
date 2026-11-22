// deploy-cloud-resource, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "deploy-cloud-resource",
	imports: ["vela/op"],
	helpers: {
		// The env-binding policy and env a cloud resource is delivered through.
		"#EnvBindingParams": all(cue("definition.#Params"), {
			policy: {
				type: cue("string"),
				default: "",
				description: "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used",
			},
			env: {
				type: cue("string"),
				required: true,
				description: "Declare the name of the env in policy",
			},
		}),
		// The Application the step runs in.
		"#ThisApp": cue(String.raw`{
	namespace: context.namespace
	name:      context.name
	...
}`),
		[Let("CloudResourceStep")]: all(cue("definition.#WorkflowStep"), {
			category: "Application Delivery",
			scope: "Application",
			params: cue("#EnvBindingParams"),
		}),
	},
	with: [cue("CloudResourceStep")],
	description: "Deploy cloud resource and deliver secret to multi clusters.",
	// Declared here so run can read it: a reference resolves lexically.
	params: cue("#EnvBindingParams"),
	run: {
		app: all(cue("op.#DeployCloudResource"), cue("#ThisApp"), {
			env: p.env,
			policy: p.policy,
		}),
	},
}));
