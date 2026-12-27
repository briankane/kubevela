// apply-component, generated from its CUE by structured.GenerateSDK.
import { context, decl, Let, local, paramRefs, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const deliveryStep = local("DeliveryStep");

console.log(defineWorkflowStep({
	name: "apply-component",
	helpers: {
		// A step delivering the Application's own components.
		[Let("DeliveryStep")]: workflowStepSchema.with({
			category: "Application Delivery",
			scope: "Application",
		}),
	},
	with: [deliveryStep],
	description: "Apply a specific component and its corresponding traits in application",
	params: decl({
		"component": t.string().describe("Specify the component name to apply"),
		"environment": t.string().describe("The project's environment to use, in place of a namespace").optional(),
		"cluster": t.string().describe("Specify the cluster").default(""),
		"namespace": t.string().describe("Specify the namespace").default(""),
	}),
	idempotent: true,
}));
