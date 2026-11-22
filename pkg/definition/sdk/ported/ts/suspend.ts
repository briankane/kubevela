// suspend, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { builtin } from "../../ts/providers";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "suspend",
	imports: ["vela/builtin"],
	description: "Suspend the current workflow, it can be resumed by 'vela workflow resume' command.",
	category: "Process Control",
	params: decl({
		"duration": t.string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
		"message": t.string().describe("The suspend message to show").optional(),
	}),
	run: {
		suspend: all(builtin.Suspend, {
			$params: {
				[If(p.duration.isSet())]: {
					duration: p.duration,
				},
				[If(p.message.isSet())]: {
					message: p.message,
				},
			},
		}),
	},
}));
