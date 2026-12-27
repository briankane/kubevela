// deploy, generated from its CUE by structured.GenerateSDK.
import { call, context, decl, eq, fmt, If, Let, local, paramRefs, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin, multicluster } from "../../ts/providers";

const p = paramRefs();
const ctx = context();
const deliveryStep = local("DeliveryStep");

console.log(defineWorkflowStep({
	name: "deploy",
	imports: ["vela/builtin", "vela/multicluster"],
	helpers: {
		// A step delivering the Application's own components.
		[Let("DeliveryStep")]: workflowStepSchema.with({
			category: "Application Delivery",
			scope: "Application",
		}),
	},
	with: [deliveryStep],
	description: "A powerful and unified deploy step for components multi-cluster delivery with policies.",
	params: decl({
		"auto": t.bool().describe("If set to false, the workflow will suspend automatically before this step, default to be true.").default(true),
		"policies": t.list(t.string()).describe("Declare the policies that used for this deployment. If not specified, the components will be deployed to the hub cluster.").default([]),
		"parallelism": t.int().describe("Maximum number of concurrent delivered components.").default(5),
		"ignoreTerraformComponent": t.bool().describe("If set false, this step will apply the components with the terraform workload.").default(true),
	}),
	idempotent: true,
	run: {
		[If(eq(p.auto, false))]: {
			suspend: call(builtin.Suspend, {
				message: fmt`Waiting approval to the deploy step \"${ctx.stepName}\"`,
			}),
		},
		deploy: call(multicluster.Deploy, {
			policies: p.policies,
			parallelism: p.parallelism,
			ignoreTerraformComponent: p.ignoreTerraformComponent,
		}),
	},
}));
