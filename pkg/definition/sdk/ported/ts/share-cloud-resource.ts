// share-cloud-resource, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "share-cloud-resource",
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
	description: "Sync secrets created by terraform component to runtime clusters so that runtime clusters can share the created cloud resource.",
	params: decl({
		"placements": t.cue(String.raw`[...{
	namespace?: string
	cluster?:   string
}]`).describe("Declare the location to bind"),
	}),
	run: {
		app: all(cue("op.#ShareCloudResource"), cue("#ThisApp"), {
			env: p.env,
			policy: p.policy,
			placements: p.placements,
		}),
	},
}));
