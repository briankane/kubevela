// deploy, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "deploy",
	imports: ["vela/builtin", "vela/multicluster"],
	prelude: String.raw`// A step delivering the Application's own components.
let DeliveryStep = definition.#WorkflowStep & {
	category: "Application Delivery"
	scope:    "Application"
}
`,
	spec: all(cue("DeliveryStep"), {
		description: "A powerful and unified deploy step for components multi-cluster delivery with policies.",
		params: decl({
			"auto": t.bool().describe("If set to false, the workflow will suspend automatically before this step, default to be true.").default(true),
			"policies": t.list(t.string()).describe("Declare the policies that used for this deployment. If not specified, the components will be deployed to the hub cluster.").default(cue("[]")),
			"parallelism": t.int().describe("Maximum number of concurrent delivered components.").default(5),
			"ignoreTerraformComponent": t.bool().describe("If set false, this step will apply the components with the terraform workload.").default(true),
		}),
		run: cue(String.raw`{
	if params.auto.value == false {
		suspend: builtin.#Suspend & {$params: message: "Waiting approval to the deploy step \"\(context.stepName)\""}
	}
	deploy: multicluster.#Deploy & {
		$params: {
			policies:                 params.policies.value
			parallelism:              params.parallelism.value
			ignoreTerraformComponent: params.ignoreTerraformComponent.value
		}
	}
}`),
	}),
}));
