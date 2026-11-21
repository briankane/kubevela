// suspend, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "suspend",
	imports: ["vela/builtin"],
	spec: {
		description: "Suspend the current workflow, it can be resumed by 'vela workflow resume' command.",
		category: "Process Control",
		params: decl({
			"duration": t.string().describe("Specify the wait duration time to resume workflow such as \"30s\", \"1min\" or \"2m15s\"").optional(),
			"message": t.string().describe("The suspend message to show").optional(),
		}),
		run: {
			suspend: cue(String.raw`builtin.#Suspend & {
	$params: {
		if params.duration.value != _|_ {
			duration: params.duration.value
		}
		if params.message.value != _|_ {
			message: params.message.value
		}
	}
}`),
		},
	},
}));
