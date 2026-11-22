// apply-component, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "apply-component",
	helpers: {
		// A step delivering the Application's own components.
		[Let("DeliveryStep")]: all(cue("definition.#WorkflowStep"), {
			category: "Application Delivery",
			scope: "Application",
		}),
	},
	spec: all(cue("DeliveryStep"), {
		description: "Apply a specific component and its corresponding traits in application",
		params: decl({
			"component": t.string().describe("Specify the component name to apply"),
			"cluster": t.string().describe("Specify the cluster").default(""),
			"namespace": t.string().describe("Specify the namespace").default(""),
		}),
	}),
}));
