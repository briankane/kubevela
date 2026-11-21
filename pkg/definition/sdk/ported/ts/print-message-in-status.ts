// print-message-in-status, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "print-message-in-status",
	imports: ["vela/builtin"],
	spec: {
		description: "print message in workflow step status",
		category: "Process Control",
		params: decl({
			"message": t.string(),
		}),
		run: {
			msg: all(cue("builtin.#Message"), {
				$params: {
					message: p.message,
				},
			}),
		},
	},
}));
