// flow-tag, decompiled by structured.DecompileCrate.
import { context, decl, paramRefs, t } from "../../../../ts/typed";
import { definePolicy } from "../../../../ts/roles";

const p = paramRefs();
const ctx = context();

export const v1FlowTag = definePolicy({
	name: "flow-tag",
	description: "Labels the Application with who tagged it.",
	params: decl({
		"by": t.string().describe("Value of the flow.example.com/tagged-by label"),
	}),
	scope: "Application",
	output: {
		labels: {
			"flow.example.com/tagged-by": p.by,
		},
	},
});
