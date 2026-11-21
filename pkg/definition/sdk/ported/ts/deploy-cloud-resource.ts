// deploy-cloud-resource, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "deploy-cloud-resource",
	imports: ["vela/op"],
	prelude: String.raw`// The env-binding policy and env a cloud resource is delivered through.
#EnvBindingParams: definition.#Params & {
	policy: {type: string, default: "", description: "Declare the name of the env-binding policy, if empty, the first env-binding policy will be used"}
	env: {type: string, required: true, description: "Declare the name of the env in policy"}
}

// The Application the step runs in.
#ThisApp: {
	namespace: context.namespace
	name:      context.name
	...
}

let CloudResourceStep = definition.#WorkflowStep & {
	category: "Application Delivery"
	scope:    "Application"
	params:   #EnvBindingParams
}
`,
	spec: all(cue("CloudResourceStep"), {
		description: "Deploy cloud resource and deliver secret to multi clusters.",
		params: cue("#EnvBindingParams"),
		run: {
			app: cue(String.raw`op.#DeployCloudResource & #ThisApp & {
	env:    params.env.value
	policy: params.policy.value
}`),
		},
	}),
}));
