// step-group, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "step-group",
	spec: {
		description: "A special step that you can declare 'subSteps' in it, 'subSteps' is an array containing any step type whose valid parameters do not include the `step-group` step type itself. The sub steps were executed in parallel.",
		category: "Process Control",
		params: decl({
		}),
		// The engine runs the sub steps; nop keeps the template from being empty, which is invalid.
		run: {
			nop: {},
		},
	},
}));
