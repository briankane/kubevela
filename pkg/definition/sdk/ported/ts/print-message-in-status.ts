// print-message-in-status, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { builtin } from "../../ts/providers";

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
			msg: call(builtin.Message, {
				message: p.message,
			}),
		},
	},
}));
