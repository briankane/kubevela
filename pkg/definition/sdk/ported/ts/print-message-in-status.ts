// print-message-in-status, generated from its CUE by structured.GenerateSDK.
import { call, context, decl, paramRefs, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin } from "../../ts/providers";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "print-message-in-status",
	imports: ["vela/builtin"],
	description: "print message in workflow step status",
	params: decl({
		"message": t.string(),
	}),
	category: "Process Control",
	idempotent: true,
	run: {
		msg: call(builtin.Message, {
			message: p.message,
		}),
	},
}));
