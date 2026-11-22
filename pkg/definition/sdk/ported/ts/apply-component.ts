// apply-component, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, local, ne, not, or, paramRefs, rawParam, t, workflowStepSchema } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";

const p = paramRefs();
const ctx = context();
const deliveryStep = local("DeliveryStep");

console.log(defineWorkflowStep({
	name: "apply-component",
	helpers: {
		// A step delivering the Application's own components.
		[Let("DeliveryStep")]: all(workflowStepSchema, {
			category: "Application Delivery",
			scope: "Application",
		}),
	},
	with: [deliveryStep],
	description: "Apply a specific component and its corresponding traits in application",
	params: decl({
		"component": t.string().describe("Specify the component name to apply"),
		"cluster": t.string().describe("Specify the cluster").default(""),
		"namespace": t.string().describe("Specify the namespace").default(""),
	}),
}));
