// list-config, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";
import { defineWorkflowStep } from "../../ts/roles";
import { config } from "../../ts/providers";

const p = paramRefs();
const ctx = context();

console.log(defineWorkflowStep({
	name: "list-config",
	imports: ["vela/config"],
	helpers: {
		// A default read from the context is not concrete when the schema is
		// published, so required keeps the parameter listed as required there.
		"#ConfigNamespace": all(cue("definition.#Parameter"), {
			type: cue("string"),
			default: ctx.namespace,
			required: true,
			description: "Specify the namespace of the config.",
		}),
		[Let("ConfigStep")]: all(cue("definition.#WorkflowStep"), {
			category: "Config Management",
		}),
	},
	with: [cue("ConfigStep")],
	description: "List the configs of a template, Config-backed and legacy, each once",
	params: decl({
		"template": t.string().describe("Specify the template of the config."),
		"namespace": rawParam("#ConfigNamespace"),
	}),
	run: {
		output: call(config.ListConfig, {
			template: p.template,
			namespace: p.namespace,
		}),
	},
}));
